// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
use crate::{
    config::{Config, Server, Store, Tunnel, valid_credentials},
    session::{Event, Session},
    transport::Failure,
    update::Updater,
};
use serde::Deserialize;
use serde_json::{Value, json};
use std::{
    collections::{HashMap, VecDeque},
    future::pending,
    net::SocketAddr,
    sync::atomic::Ordering::Relaxed,
    time::{Duration, Instant},
};
use tokio::{sync::mpsc, task::JoinSet, time::interval};

#[derive(Deserialize)]
#[serde(tag = "op", rename_all = "camelCase", deny_unknown_fields)]
pub enum Command {
    Boot,
    CheckUpdates,
    AutoCheck {
        enabled: bool,
    },
    DownloadUpdate {
        version: String,
    },
    CancelUpdate,
    RestartUpdate {
        version: String,
    },
    OpenUpdates,
    AutoConnect {
        enabled: bool,
    },
    Connect,
    Disconnect,
    RetryTunnel {
        id: String,
    },
    Configure {
        host: String,
        port: u16,
        token: String,
    },
    Trust {
        fingerprint: String,
    },
    Preferences {
        language: String,
        dark: bool,
    },
    Resolve {
        #[serde(default)]
        protocol: String,
        id: String,
        key: String,
        request: u32,
    },
    Create {
        request: u32,
        name: String,
        local: SocketAddr,
    },
    Edit {
        id: String,
        name: String,
        local: SocketAddr,
    },
    Toggle {
        id: String,
        enabled: bool,
    },
    Remove {
        id: String,
    },
    Clear,
    CancelResolve,
}
struct Draft {
    request: u32,
    transaction: String,
    try_udp: bool,
    tunnel: Tunnel,
    sent: Instant,
}
struct Log {
    time: u64,
    level: &'static str,
    code: &'static str,
    name: String,
}
type Status = &'static str;
type Outcome = Result<(), Status>;

// This single actor owns persisted settings and the live connection. The webview
// receives projections only, not tokens, tunnel keys or arbitrary server text.
pub struct App {
    updates: Updater,
    resume_on_boot: bool,
    store: Store,
    cfg: Config,
    emit: Box<dyn Fn(Value) + Send>,
    connection: JoinSet<Result<Session, Failure>>,
    session: Option<Session>,
    status: Status,
    rows: HashMap<String, Status>,
    logs: VecDeque<Log>,
    challenge: String,
    draft: Option<Draft>,
    retry: Option<Instant>,
    backoff: u64,
    registering: HashMap<String, Instant>,
}
impl App {
    pub fn new(
        store: Store,
        cfg: Config,
        resume_on_boot: bool,
        emit: impl Fn(Value) + Send + 'static,
    ) -> Self {
        Self {
            updates: Updater::new(store.updates_dir()),
            resume_on_boot,
            store,
            cfg,
            emit: Box::new(emit),
            connection: JoinSet::new(),
            session: None,
            status: "offline",
            rows: HashMap::new(),
            logs: VecDeque::new(),
            challenge: String::new(),
            draft: None,
            retry: None,
            backoff: 2,
            registering: HashMap::new(),
        }
    }
    fn log(&mut self, level: Status, code: Status, name: &str) {
        if self.logs.len() == 300 {
            self.logs.pop_front();
        }
        let time = std::time::UNIX_EPOCH
            .elapsed()
            .unwrap_or_default()
            .as_secs();
        self.logs.push_back(Log {
            time,
            level,
            code,
            name: name.to_owned(),
        });
    }
    fn retry_seconds(&self) -> Option<u64> {
        self.retry.map(|deadline| {
            let remaining = deadline.saturating_duration_since(Instant::now());
            remaining.as_secs() + u64::from(remaining.subsec_nanos() != 0)
        })
    }
    fn snapshot(&self) {
        let s = &self.cfg.server;
        let tunnels: Vec<_> = self
            .cfg
            .tunnels
            .iter()
            .map(|t| {
                let fallback = if t.enabled { "waiting" } else { "paused" };
                json!({
                    "id": t.id, "name": t.name, "local": t.local,
                    "protocol": t.protocol, "remote": t.remote, "enabled": t.enabled,
                    "address": t.address(&s.host),
                    "status": self.rows.get(&t.id).copied().unwrap_or(fallback),
                })
            })
            .collect();
        let logs: Vec<_> = self
            .logs
            .iter()
            .rev()
            .map(|l| json!([l.time, l.level, l.code, l.name]))
            .collect();
        (self.emit)(json!({
            "event": "state", "version": env!("CARGO_PKG_VERSION"),
            "update": self.updates.snapshot(!self.cfg.disable_update_checks),
            "autoConnect": self.cfg.auto_connect, "retryIn": self.retry_seconds(),
            "host": s.host, "port": s.port, "language": self.cfg.language, "dark": self.cfg.dark,
            "status": self.status, "serverVersion": self.session.as_ref().map(|s| &s.version),
            "challenge": self.challenge, "pinned": s.fingerprint, "tunnels": tunnels, "logs": logs,
        }));
    }
    fn save(&mut self, next: Config) -> Outcome {
        if !next.valid() {
            return Err("invalid");
        }
        self.store.save(&next).map_err(|_| "storage")?;
        self.cfg = next;
        Ok(())
    }
    fn stop(&mut self) {
        self.registering.clear();
        self.connection = JoinSet::new();
        self.session = None;
        self.retry = None;
        self.rows.clear();
        self.draft = None;
        self.challenge.clear();
        self.status = "offline";
    }
    fn start(&mut self) -> Outcome {
        if self.cfg.server.host.is_empty() {
            return Err("setup");
        }
        self.stop();
        self.status = "connecting";
        self.connection
            .spawn(Session::connect(self.cfg.server.clone()));
        self.log("info", "connecting", "");
        Ok(())
    }
    fn lost(&mut self) {
        self.stop();
        self.status = "retry";
        self.retry = Some(Instant::now() + Duration::from_secs(self.backoff));
        self.backoff = (self.backoff * 2).min(30);
        self.log("warn", "retry", "");
    }
    async fn connected(&mut self, result: Result<Session, Failure>) -> Outcome {
        match result {
            Err(Failure::Trust(fp)) => {
                self.challenge = fp;
                self.status = "trust";
                self.log("warn", "trust", "")
            }
            Err(Failure::Network) => self.lost(),
            Err(reason) => {
                self.stop();
                self.status = if matches!(reason, Failure::Login) {
                    "authError"
                } else {
                    "incompatible"
                };
                self.log("error", self.status, "")
            }
            Ok(session) => {
                self.status = "online";
                self.session = Some(session);
                self.log("ok", "online", "");
                for t in self.cfg.tunnels.clone().into_iter().filter(|t| t.enabled) {
                    self.register(&t).await?
                }
            }
        }
        Ok(())
    }
    async fn register(&mut self, t: &Tunnel) -> Outcome {
        if let Some(session) = &mut self.session {
            self.rows.insert(t.id.clone(), "starting");
            self.registering.insert(t.id.clone(), Instant::now());
            session.register(t).await.map_err(|_| "network")?;
        }
        Ok(())
    }
    async fn command(&mut self, cmd: Command) -> Outcome {
        if self.updates.installing() {
            return Ok(());
        }
        let mut next = self.cfg.clone();
        match cmd {
            Command::Boot => {
                self.updates.auto_check(!self.cfg.disable_update_checks);
                if std::mem::take(&mut self.resume_on_boot) && self.status == "offline" {
                    self.start()?;
                }
            }
            Command::CheckUpdates => self.updates.check(),
            Command::AutoCheck { enabled } => {
                next.disable_update_checks = !enabled;
                self.save(next)?;
                self.updates.auto_check(enabled);
            }
            Command::DownloadUpdate { version } => self.updates.download(&version)?,
            Command::CancelUpdate => self.updates.cancel_download(),
            Command::RestartUpdate { version } => {
                self.updates.restart(
                    &version,
                    matches!(self.status, "online" | "connecting" | "retry"),
                )?;
            }
            Command::OpenUpdates => self.updates.open_folder()?,
            Command::AutoConnect { enabled } => {
                if enabled && next.server.fingerprint.is_empty() {
                    return Err("verifyFirst");
                }
                next.auto_connect = enabled;
                self.save(next)?;
            }
            Command::Clear => self.logs.clear(),
            Command::CancelResolve => self.draft = None,
            Command::Connect => {
                // A click on Retry can arrive after the timer has already fired.
                if matches!(self.status, "online" | "connecting" | "trust") {
                    return Ok(());
                }
                self.backoff = 2;
                self.start()?
            }
            Command::RetryTunnel { id } => {
                // Never close an active route or retry a changed binding implicitly.
                if self.session.is_none() {
                    return Err("needConnection");
                }
                if self.rows.get(&id) == Some(&"rejected") {
                    let tunnel = next
                        .tunnels
                        .iter()
                        .find(|t| t.id == id && t.enabled)
                        .ok_or("invalid")?;
                    self.register(tunnel).await?;
                }
            }
            Command::Disconnect => {
                self.stop();
                self.log("info", "offline", "")
            }
            Command::Configure { host, port, token } => {
                let host = host.trim().to_ascii_lowercase();
                let same = host == next.server.host && port == next.server.port;
                if !same && !next.tunnels.is_empty() {
                    return Err("serverLocked");
                }
                if !same && token.is_empty() {
                    return Err("needToken");
                }
                if !same {
                    next.auto_connect = false;
                }
                next.server = Server {
                    host,
                    port,
                    token: if token.is_empty() {
                        next.server.token
                    } else {
                        token
                    },
                    fingerprint: if same {
                        next.server.fingerprint
                    } else {
                        String::new()
                    },
                };
                self.save(next)?;
                self.backoff = 2;
                self.start()?;
                (self.emit)(json!({"event":"saved"}));
            }
            Command::Preferences { language, dark } => {
                if !matches!(language.as_str(), "zh-CN" | "en" | "ja") {
                    return Err("invalid");
                }
                next.language = language;
                next.dark = dark;
                self.save(next)?;
            }
            Command::Trust { fingerprint } => {
                if self.status != "trust" || fingerprint.is_empty() || self.challenge != fingerprint
                {
                    return Err("invalid");
                }
                next.server.fingerprint = fingerprint;
                self.save(next)?;
                self.start()?;
            }
            Command::Resolve {
                protocol,
                id,
                key,
                request,
            } => {
                self.draft = None;
                if !valid_credentials(
                    if protocol.is_empty() {
                        "tcp"
                    } else {
                        &protocol
                    },
                    &id,
                    &key,
                ) {
                    return Err("badCredentials");
                }
                if next.tunnels.iter().any(|t| t.id == id) {
                    return Err("duplicate");
                }
                let session = self.session.as_mut().ok_or("needConnection")?;
                let try_udp = protocol.is_empty() && !session.tunnel_routes;
                let draft = Draft {
                    request,
                    transaction: request.to_string(),
                    try_udp,
                    sent: Instant::now(),
                    tunnel: Tunnel {
                        name: String::new(),
                        local: SocketAddr::from(([127, 0, 0, 1], 0)),
                        remote: 0,
                        target: Default::default(),
                        protocol: if try_udp { "tcp".to_string() } else { protocol },
                        id,
                        key,
                        enabled: true,
                    },
                };
                session
                    .resolve(&draft.tunnel, &draft.transaction)
                    .await
                    .map_err(|_| "network")?;
                self.draft = Some(draft);
            }
            Command::Create {
                request,
                name,
                local,
            } => {
                let draft = self
                    .draft
                    .as_ref()
                    .filter(|d| {
                        d.request == request
                            && d.tunnel.valid_target()
                            && d.sent.elapsed().as_secs() < 120
                    })
                    .ok_or("resolveFirst")?;
                let t = Tunnel {
                    name: name.trim().into(),
                    local,
                    ..draft.tunnel.clone()
                };
                if next
                    .tunnels
                    .iter()
                    .any(|row| (t.remote != 0 && row.remote == t.remote) || row.name == t.name)
                {
                    return Err("duplicate");
                }
                next.tunnels.push(t.clone());
                self.save(next)?;
                self.draft = None;
                (self.emit)(json!({"event":"saved"}));
                self.register(&t).await?;
            }
            op @ (Command::Toggle { .. } | Command::Remove { .. } | Command::Edit { .. }) => {
                let id = match &op {
                    Command::Toggle { id, .. }
                    | Command::Remove { id }
                    | Command::Edit { id, .. } => id,
                    _ => unreachable!(),
                };
                let i = next
                    .tunnels
                    .iter()
                    .position(|t| t.id == *id)
                    .ok_or("invalid")?;
                let old = next.tunnels[i].clone();
                if self.registering.contains_key(&old.id) {
                    return Err("starting");
                }
                match op {
                    Command::Toggle { enabled, .. } => next.tunnels[i].enabled = enabled,
                    Command::Edit { name, local, .. } => {
                        if next
                            .tunnels
                            .iter()
                            .any(|t| t.id != old.id && t.name == name.trim())
                        {
                            return Err("duplicate");
                        }
                        next.tunnels[i].name = name.trim().to_owned();
                        next.tunnels[i].local = local;
                    }
                    Command::Remove { .. } => {
                        next.tunnels.remove(i);
                    }
                    _ => unreachable!(),
                }
                self.save(next)?;
                self.rows.remove(&old.id);
                (self.emit)(json!({"event":"saved"}));
                if old.enabled
                    && let Some(s) = &mut self.session
                {
                    s.close(&old.name).await.map_err(|_| "network")?;
                }
                if let Some(t) = self
                    .cfg
                    .tunnels
                    .iter()
                    .find(|t| t.id == old.id && t.enabled)
                    .cloned()
                {
                    self.register(&t).await?
                } else {
                    self.log(
                        "info",
                        if self.cfg.tunnels.iter().any(|t| t.id == old.id) {
                            "paused"
                        } else {
                            "removed"
                        },
                        &old.name,
                    );
                }
            }
        }
        Ok(())
    }
    async fn network(&mut self, event: Event) -> Outcome {
        let Some(s) = &mut self.session else {
            return Ok(());
        };
        match event {
            Event::Closed => return Err("network"),
            Event::LocalError(name) => self.log("warn", "localError", &name),
            Event::Message((kind, m)) => match kind {
                b'r' => s.work(&self.cfg.server.token),
                b'4' => {
                    if m.get("error").is_some() {
                        return Err("network");
                    }
                    s.pong();
                    self.backoff = 2;
                }
                b'7' => {
                    let Some(d) = self.draft.as_mut() else {
                        return Ok(());
                    };
                    if m["transaction_id"] != d.transaction || d.tunnel.valid_target() {
                        return Ok(());
                    }
                    let port = m["remote_port"]
                        .as_u64()
                        .and_then(|n| u16::try_from(n).ok())
                        .unwrap_or(0);
                    if port == 0 && d.try_udp {
                        d.try_udp = false;
                        d.transaction.push_str("-udp");
                        d.tunnel.protocol = "udp".to_string();
                        s.resolve(&d.tunnel, &d.transaction)
                            .await
                            .map_err(|_| "network")?;
                        return Ok(());
                    }
                    if s.tunnel_routes {
                        let protocol = m["proxy_type"].as_str().unwrap_or_default();
                        if protocol == "xtcp" {
                            self.draft = None;
                            return Err("xtcpRequiresGo");
                        }
                        if protocol.is_empty()
                            || (!d.tunnel.protocol.is_empty() && d.tunnel.protocol != protocol)
                        {
                            self.draft = None;
                            return Err("badCredentials");
                        }
                        d.tunnel.protocol = protocol.to_owned();
                    }
                    d.tunnel.remote = port;
                    let Ok(target) = serde_json::from_value(m) else {
                        self.draft = None;
                        return Err("badCredentials");
                    };
                    d.tunnel.target = target;
                    if !d.tunnel.valid_target() {
                        self.draft = None;
                        return Err("badCredentials");
                    }
                    (self.emit)(json!({"event":"resolved","request":d.request,"port":port,
                        "protocol":d.tunnel.protocol, "address":d.tunnel.address(&self.cfg.server.host),
                        "service":d.tunnel.target.service_name}));
                }
                b'2' => {
                    let Some(t) = self
                        .cfg
                        .tunnels
                        .iter()
                        .find(|t| t.enabled && m["proxy_name"] == t.name)
                    else {
                        return Ok(());
                    };
                    if self.registering.remove(&t.id).is_none() {
                        return Ok(());
                    }
                    let name = t.name.clone();
                    let status = if m.get("error").is_some() {
                        "rejected"
                    } else if m["remote_addr"] != t.wire_address() {
                        s.close(&name).await.map_err(|_| "network")?;
                        "portChanged"
                    } else {
                        s.activate(t);
                        "active"
                    };
                    self.rows.insert(t.id.clone(), status);
                    self.log(
                        if status == "active" { "ok" } else { "error" },
                        status,
                        &name,
                    );
                }
                _ => (),
            },
        }
        Ok(())
    }
    async fn tick(&mut self) -> Outcome {
        // Registration has no transaction ID. Reconnect before retrying so a
        // late reply can never activate a newly edited route under the same name.
        if self
            .registering
            .values()
            .any(|at| at.elapsed() > Duration::from_secs(20))
        {
            return Err("network");
        }
        match self.retry_seconds() {
            Some(0) => {
                self.start()?;
                self.snapshot();
            }
            Some(seconds) => (self.emit)(json!({"event":"retry", "retryIn":seconds})),
            None => (),
        }
        if let Some(d) = &self.draft
            && d.sent.elapsed().as_secs() >= if d.tunnel.valid_target() { 120 } else { 10 }
        {
            self.draft = None;
            return Err("resolveTimeout");
        }
        if let Some(s) = &mut self.session {
            s.heartbeat(&self.cfg.server.token)
                .await
                .map_err(|_| "network")?;
            (self.emit)(json!({
                "event": "metrics", "up": s.traffic.up.load(Relaxed), "down": s.traffic.down.load(Relaxed),
                "latency": s.latency, "seconds": s.started.elapsed().as_secs(),
            }));
        }
        Ok(())
    }
    pub async fn run(mut self, mut commands: mpsc::Receiver<Command>) {
        let mut tick = interval(Duration::from_secs(1));
        let period = Duration::from_secs(12 * 60 * 60);
        let mut update_tick =
            tokio::time::interval_at(tokio::time::Instant::now() + period, period);
        update_tick.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
        loop {
            let outcome = tokio::select! {
                cmd = commands.recv() => match cmd {
                    Some(c) => self.command(c).await,
                    None => break,
                },
                Some(result) = self.connection.join_next() => {
                    self.connected(result.unwrap_or(Err(Failure::Network))).await
                }
                restarted = self.updates.advance(), if self.updates.busy() => {
                    if restarted {
                        (self.emit)(json!({"event":"relaunch"}));
                        break;
                    }
                    (self.emit)(json!({"event":"update", "update":self.updates.snapshot(!self.cfg.disable_update_checks)}));
                    continue;
                }
                _ = update_tick.tick() => {
                    self.updates.auto_check(!self.cfg.disable_update_checks);
                    Ok(())
                }
                event = async {
                    match &mut self.session {
                        Some(s) => s.next().await,
                        None => pending().await,
                    }
                } => {
                    let frequent = matches!(event, Event::Message((b'r' | b'4', _)));
                    let result = self.network(event).await;
                    if frequent && result.is_ok() { continue; }
                    result
                }
                _ = tick.tick() => match self.tick().await {
                    Ok(()) => continue,
                    err => err,
                }
            };
            if let Err(reason) = outcome {
                if reason == "network" {
                    self.lost();
                }
                (self.emit)(json!({"event":"error","reason":reason}));
            }
            self.snapshot();
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn create_accepts_only_a_resolution_reference_and_local_target() {
        let mut message = json!({
            "op": "create", "name": "site", "local": "127.0.0.1:8080", "request": 5
        });
        assert!(serde_json::from_value::<Command>(message.clone()).is_ok());
        message["remote"] = json!(7002);
        assert!(serde_json::from_value::<Command>(message).is_err());
    }
}
