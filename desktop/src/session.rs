// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
use crate::{
    config::{Server, Tunnel},
    relay::{self, Route, Routes, Traffic},
    transport::{Failure, Mux, Stream},
    wire::{self, Frame},
};
use serde_json::{Value, json};
use std::{
    io,
    sync::Arc,
    time::{Duration, Instant},
};
use tokio::{io::WriteHalf, sync::mpsc, task::JoinSet, time::timeout};
use tokio_util::task::AbortOnDropHandle;

// Yamux drops the entire connection when opening its 513th stream. Leave room
// for the control stream and for recently closed streams still being drained.
const MAX_WORKERS: usize = 256;

pub struct Session {
    mux: Arc<Mux>,
    run_id: String,
    tx: wire::Writer<WriteHalf<Stream>>,
    rx: mpsc::Receiver<Frame>,
    _reader: AbortOnDropHandle<()>,
    routes: Routes,
    workers: JoinSet<Option<String>>,
    pub version: String,
    pub tunnel_routes: bool,
    pub traffic: Arc<Traffic>,
    pub latency: Option<u128>,
    pub started: Instant,
    ping: Option<Instant>,
    last_pong: Instant,
}

pub enum Event {
    Message(Frame),
    Closed,
    LocalError(String),
}

impl Session {
    pub async fn connect(server: Server) -> Result<Self, Failure> {
        timeout(Duration::from_secs(12), Self::login(server))
            .await
            .unwrap_or(Err(Failure::Network))
    }
    async fn login(server: Server) -> Result<Self, Failure> {
        let mux = Arc::new(Mux::connect(&server).await?);
        let mut control = mux.open().await?;
        let mut login = wire::auth(&server.token);
        login["version"] = json!(env!("CARGO_PKG_VERSION"));
        login["hostname"] = json!("frpc-desktop");
        login["os"] = json!("windows");
        login["arch"] = json!("amd64");
        wire::write(&mut control, b'o', &login).await?;
        let (kind, resp) = wire::read(&mut control, None).await?;
        if kind != b'1' || resp.get("error").is_some() {
            return Err(Failure::Login);
        }
        if resp["tunnel_auth"] != true {
            return Err(Failure::Version);
        }
        let run_id = resp["run_id"]
            .as_str()
            .filter(|s| !s.is_empty())
            .ok_or(Failure::Login)?
            .to_owned();
        let version = resp["version"]
            .as_str()
            .unwrap_or_default()
            .chars()
            .filter(|c| c.is_ascii_alphanumeric() || ".-".contains(*c))
            .take(40)
            .collect();
        let (mut r, w) = tokio::io::split(control);
        let key = wire::control_key(&server.token);
        let tx = wire::Writer::new(w, key).await?;
        let (frames, rx) = mpsc::channel(128);
        // Never cancel a partial frame when the UI issues a command.
        let reader = tokio::spawn(async move {
            let Ok(mut cipher) = wire::reader(&mut r, key).await else {
                return;
            };
            while let Ok(msg) = wire::read(&mut r, Some(&mut cipher)).await {
                if frames.send(msg).await.is_err() {
                    return;
                }
            }
        });
        let now = Instant::now();
        Ok(Self {
            mux,
            run_id,
            tx,
            rx,
            _reader: AbortOnDropHandle::new(reader),
            routes: Routes::default(),
            workers: JoinSet::new(),
            version,
            tunnel_routes: resp["tunnel_routes"] == true,
            traffic: Arc::default(),
            latency: None,
            started: now,
            ping: None,
            last_pong: now,
        })
    }
    pub async fn next(&mut self) -> Event {
        loop {
            tokio::select! {
                frame = self.rx.recv() => return frame.map(Event::Message).unwrap_or(Event::Closed),
                worker = self.workers.join_next(), if !self.workers.is_empty() => {
                    if let Some(Ok(Some(name))) = worker {
                        return Event::LocalError(name);
                    }
                }
            }
        }
    }
    pub async fn send(&mut self, kind: u8, data: Value) -> io::Result<()> {
        timeout(Duration::from_secs(5), self.tx.send(kind, &data)).await?
    }
    pub async fn resolve(&mut self, t: &Tunnel, transaction: &str) -> io::Result<()> {
        self.send(
            b't',
            json!({
                "transaction_id": transaction, "proxy_type": t.protocol,
                "tunnel_id": t.id, "tunnel_key": t.key,
            }),
        )
        .await
    }
    pub async fn register(&mut self, t: &Tunnel) -> io::Result<()> {
        let mut msg = json!({
            "proxy_name": t.name, "proxy_type": t.protocol,
            "remote_port": 0, "tunnel_id": t.id, "tunnel_key": t.key,
        });
        if !t.target.domain.is_empty() {
            msg["custom_domains"] = json!([t.target.domain]);
            if t.protocol == "http" {
                msg["locations"] = json!([t.target.path]);
            }
            if t.protocol == "tcpmux" {
                msg["multiplexer"] = json!("httpconnect");
            }
        }
        self.send(b'p', msg).await
    }
    pub fn activate(&self, t: &Tunnel) {
        let route = Route {
            local: t.local,
            udp: matches!(t.protocol.as_str(), "udp" | "sudp"),
            cancel: Default::default(),
        };
        if let Some(old) = self.routes.write().unwrap().insert(t.name.clone(), route) {
            old.cancel.cancel()
        }
    }
    pub async fn close(&mut self, name: &str) -> io::Result<()> {
        if let Some(route) = self.routes.write().unwrap().remove(name) {
            route.cancel.cancel()
        }
        self.send(b'c', json!({"proxy_name":name})).await
    }
    pub fn work(&mut self, token: &str) {
        if self.workers.len() >= MAX_WORKERS {
            return;
        }
        let mut auth = wire::auth(token);
        auth["run_id"] = json!(self.run_id);
        self.workers.spawn(relay::work(
            self.mux.clone(),
            auth,
            self.routes.clone(),
            self.traffic.clone(),
        ));
    }
    pub async fn heartbeat(&mut self, token: &str) -> io::Result<()> {
        if let Some(when) = self.ping {
            if when.elapsed() > Duration::from_secs(15) {
                return Err(io::ErrorKind::TimedOut.into());
            }
        } else if self.latency.is_none() || self.last_pong.elapsed() >= Duration::from_secs(10) {
            self.ping = Some(Instant::now());
            self.send(b'h', wire::auth(token)).await?;
        }
        Ok(())
    }
    pub fn pong(&mut self) {
        self.last_pong = Instant::now();
        self.latency = self.ping.take().map(|t| t.elapsed().as_millis().max(1));
    }
}
