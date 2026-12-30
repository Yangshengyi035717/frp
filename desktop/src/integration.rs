// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
//! Opt-in loopback test. Set FRPS_TEST_BIN to this fork's frps.exe, then run
//! cargo test --locked --release frps_round_trip -- --ignored
use crate::{
    app::{App, Command},
    config::Store,
};
use serde_json::{Value, json};
use std::{
    env, fs,
    net::{Ipv4Addr, SocketAddr},
    path::PathBuf,
    process::{Child, Command as Process, Stdio},
    time::Duration,
};
use tokio::{
    io::{AsyncReadExt, AsyncWriteExt},
    net::{TcpListener, TcpStream, UdpSocket},
    sync::mpsc,
    time::{sleep, timeout},
};

const HOST: Ipv4Addr = Ipv4Addr::LOCALHOST;
const LIMIT: Duration = Duration::from_secs(15);

fn random() -> String {
    let mut bytes = [0; 16];
    getrandom::fill(&mut bytes).unwrap();
    format!("{:032x}", u128::from_le_bytes(bytes))
}

struct Frps {
    dir: PathBuf,
    bin: PathBuf,
    child: Option<Child>,
    web: u16,
}

impl Drop for Frps {
    fn drop(&mut self) {
        self.stop();
        let _ = fs::remove_dir_all(&self.dir);
    }
}

impl Frps {
    fn stop(&mut self) {
        if let Some(mut child) = self.child.take() {
            let _ = child.kill();
            let _ = child.wait();
        }
    }
    async fn start(&mut self) {
        let child = self.child.insert(
            Process::new(&self.bin)
                .current_dir(&self.dir)
                .args(["-c", "frps.toml"])
                .stdout(Stdio::null())
                .stderr(Stdio::null())
                .spawn()
                .unwrap(),
        );
        timeout(LIMIT, async {
            loop {
                assert!(
                    child.try_wait().unwrap().is_none(),
                    "frps exited during startup"
                );
                if TcpStream::connect((HOST, self.web)).await.is_ok() {
                    break;
                }
                sleep(Duration::from_millis(50)).await;
            }
        })
        .await
        .expect("frps startup timeout");
    }
    // HTTP/1.0 avoids chunked encoding and keeps the test independent of a browser.
    async fn request(&self, path: &str, cookie: &str, data: Option<Value>) -> (String, String) {
        let method = if data.is_some() { "POST" } else { "GET" };
        let body = data.map(|data| data.to_string()).unwrap_or_default();
        let request = format!(
            "{method} {path} HTTP/1.0\r\nHost: {HOST}:{}\r\nCookie: {cookie}\r\nX-Frp-Dashboard: 1\r\nContent-Type: application/json\r\nContent-Length: {}\r\n\r\n{body}",
            self.web,
            body.len()
        );
        let mut stream = TcpStream::connect((HOST, self.web)).await.unwrap();
        stream.write_all(request.as_bytes()).await.unwrap();
        let mut text = String::new();
        timeout(LIMIT, stream.read_to_string(&mut text))
            .await
            .unwrap()
            .unwrap();
        let (head, body) = text.split_once("\r\n\r\n").unwrap();
        assert!(
            head.starts_with("HTTP/1.0 2"),
            "frps dashboard {method} failed: {path}"
        );
        (head.to_string(), body.to_string())
    }
    async fn issue(&self, cookie: &str, protocol: &str) -> Value {
        let (_, body) = self
            .request(
                "/api/v2/system/tunnels",
                cookie,
                Some(json!({"type":protocol,"remotePort":0})),
            )
            .await;
        serde_json::from_str::<Value>(&body).unwrap()["data"].take()
    }

    async fn wait_for_pause(&self, cookie: &str, id: &str) {
        timeout(LIMIT, async {
            loop {
                let (_, body) = self.request("/api/v2/system/tunnels", cookie, None).await;
                let response = serde_json::from_str::<Value>(&body).unwrap();
                let rows = response["data"]["tunnels"].as_array().unwrap();
                if rows
                    .iter()
                    .any(|row| row["id"] == id && row["active"] == false)
                {
                    return;
                }
                sleep(Duration::from_millis(50)).await;
            }
        })
        .await
        .expect("frps did not release the paused proxy");
    }
}

struct Client {
    tx: mpsc::Sender<Command>,
    rx: mpsc::UnboundedReceiver<Value>,
}

impl Client {
    async fn send(&self, command: Command) {
        self.tx.send(command).await.unwrap();
    }
    async fn until(&mut self, label: &str, matches: impl Fn(&Value) -> bool) -> Value {
        timeout(LIMIT, async {
            while let Some(v) = self.rx.recv().await {
                if matches(&v) {
                    return v;
                }
            }
            panic!("client stopped while waiting for {label}")
        })
        .await
        .unwrap_or_else(|_| panic!("timeout waiting for {label}"))
    }
    async fn state(&mut self, status: &str) -> Value {
        self.until(status, |v| v["status"] == status).await
    }
    async fn activate(&mut self, binding: &Value, request: u32, local: SocketAddr) -> u16 {
        let name = binding["type"].as_str().unwrap().to_owned();
        self.send(Command::Resolve {
            protocol: String::new(),
            id: binding["id"].as_str().unwrap().to_owned(),
            key: binding["key"].as_str().unwrap().to_owned(),
            request,
        })
        .await;
        let result = self
            .until("port resolution", |v| {
                v["event"] == "resolved" && v["request"] == request
            })
            .await;
        assert_eq!(result["port"], binding["remotePort"]);
        assert_eq!(result["protocol"], name);
        if result["port"] != 0 {
            assert_eq!(result["address"], format!("{}:{}", HOST, result["port"]));
        }
        self.send(Command::Create {
            request,
            name: name.clone(),
            local,
        })
        .await;
        self.until("active proxy", |v| {
            v["tunnels"].as_array().is_some_and(|rows| {
                rows.iter().any(|row| {
                    row["name"] == name
                        && row["status"] == "active"
                        && row["address"] == result["address"]
                })
            })
        })
        .await;
        u16::try_from(result["port"].as_u64().unwrap()).unwrap()
    }
}

async fn tcp_echo(listener: &TcpListener, remote: u16, byte: u8) {
    let payload = vec![byte; 600_000];
    let echo = async {
        let (mut socket, _) = listener.accept().await.unwrap();
        let (mut read, mut write) = socket.split();
        tokio::io::copy(&mut read, &mut write).await.unwrap();
    };
    let client = async {
        let mut socket = TcpStream::connect((HOST, remote)).await.unwrap();
        let (mut read, mut write) = socket.split();
        let mut received = vec![0; payload.len()];
        tokio::try_join!(write.write_all(&payload), read.read_exact(&mut received)).unwrap();
        assert!(received == payload);
    };
    timeout(LIMIT, async {
        tokio::join!(echo, client);
    })
    .await
    .expect("TCP echo timeout");
}

async fn udp_echo(socket: &UdpSocket, remote: u16, byte: u8) {
    let client = UdpSocket::bind((HOST, 0)).await.unwrap();
    client.connect((HOST, remote)).await.unwrap();
    let payload = [byte; 1200];
    client.send(&payload).await.unwrap();
    let mut buf = [0; 1500];
    let (n, addr) = socket.recv_from(&mut buf).await.unwrap();
    socket.send_to(&buf[..n], addr).await.unwrap();
    let n = client.recv(&mut buf).await.unwrap();
    assert!(buf[..n] == payload);
}

#[tokio::test]
#[ignore = "requires FRPS_TEST_BIN pointing to this fork's frps.exe"]
async fn frps_round_trip() {
    let bin = PathBuf::from(env::var_os("FRPS_TEST_BIN").expect("set FRPS_TEST_BIN"))
        .canonicalize()
        .unwrap();
    let token = random();
    let password = random();
    let tcp = TcpListener::bind((HOST, 0)).await.unwrap();
    let udp = UdpSocket::bind((HOST, 0)).await.unwrap();
    // Windows can assign a run of ephemeral TCP ports excluded from UDP.
    // Sample independent ports and reserve both protocols until frps starts.
    let mut ports = Vec::new();
    let mut listeners = Vec::new();
    for _ in 0..32 {
        let mut choice = [0; 2];
        getrandom::fill(&mut choice).unwrap();
        let port = 20_000 + u16::from_le_bytes(choice) % 25_000;
        let Ok(listener) = TcpListener::bind((HOST, port)).await else {
            continue;
        };
        let addr = listener.local_addr().unwrap();
        if let Ok(socket) = UdpSocket::bind(addr).await {
            ports.push(addr.port());
            listeners.push((listener, socket));
            if ports.len() == 7 {
                break;
            }
        }
    }
    assert_eq!(ports.len(), 7, "could not reserve paired TCP/UDP ports");
    let dir = env::temp_dir().join(format!("frpc-desktop-{}", random()));
    fs::create_dir(&dir).unwrap();
    let mut server = Frps {
        bin,
        dir,
        web: ports[1],
        child: None,
    };
    fs::write(
        server.dir.join("frps.toml"),
        format!(
            r#"
bindAddr = "127.0.0.1"
proxyBindAddr = "127.0.0.1"
bindPort = {}
vhostHTTPPort = {}
vhostHTTPSPort = {}
tcpmuxHTTPConnectPort = {}
auth.token = "{token}"
auth.additionalScopes = ["HeartBeats", "NewWorkConns"]
transport.tls.force = true
webServer.addr = "127.0.0.1"
webServer.port = {}
webServer.user = "test"
webServer.password = "{password}"
allowPorts = [{{single={}}},{{single={}}}]
autoAssignPortsOnly = true
"#,
            ports[0], ports[4], ports[5], ports[6], ports[1], ports[2], ports[3]
        ),
    )
    .unwrap();
    drop(listeners);
    server.start().await;
    let (headers, _) = server
        .request(
            "/api/session",
            "",
            Some(json!({"username":"test","password":password})),
        )
        .await;
    let cookie = headers
        .lines()
        .find_map(|s| s.strip_prefix("Set-Cookie: "))
        .unwrap()
        .split(';')
        .next()
        .unwrap();
    let tcp_binding = server.issue(cookie, "tcp").await;
    let udp_binding = server.issue(cookie, "udp").await;
    let mut named = Vec::new();
    for route in [
        json!({"type":"http","domain":"example.test","path":"/app"}),
        json!({"type":"https","domain":"example.test"}),
        json!({"type":"tcpmux","domain":"example.test"}),
        json!({"type":"stcp","serviceName":"stcp"}),
        json!({"type":"sudp","serviceName":"sudp"}),
    ] {
        let (_, body) = server
            .request("/api/v2/system/tunnels", cookie, Some(route))
            .await;
        named.push(serde_json::from_str::<Value>(&body).unwrap()["data"].take());
    }
    let id = tcp_binding["id"].as_str().unwrap().to_owned();
    let mut secrets = vec![
        token.clone(),
        password,
        tcp_binding["key"].as_str().unwrap().to_owned(),
        udp_binding["key"].as_str().unwrap().to_owned(),
    ];
    secrets.extend(named.iter().map(|b| b["key"].as_str().unwrap().to_owned()));
    let (events, rx) = mpsc::unbounded_channel();
    let (tx, commands) = mpsc::channel(8);
    let mut app = Client { tx, rx };
    let (store, config) = Store::open(&server.dir).unwrap();
    let actor = App::new(store, config, false, move |event| {
        let data = event.to_string();
        assert!(
            !secrets.iter().any(|s| data.contains(s)),
            "secret in webview event"
        );
        let _ = events.send(event);
    });
    let task = tokio::spawn(actor.run(commands));
    app.send(Command::Configure {
        host: HOST.to_string(),
        port: ports[0],
        token,
    })
    .await;
    let first = app.state("trust").await;
    assert_eq!(first["autoConnect"], false);
    app.send(Command::AutoConnect { enabled: true }).await;
    app.until("unverified startup refused", |v| {
        v["reason"] == "verifyFirst"
    })
    .await;
    let fingerprint = first["challenge"].as_str().unwrap().to_owned();
    assert_eq!(fingerprint.len(), 64);
    assert_eq!(first["pinned"], "");
    app.send(Command::Trust {
        fingerprint: fingerprint.clone(),
    })
    .await;
    assert_eq!(app.state("online").await["pinned"], fingerprint);
    app.send(Command::AutoConnect { enabled: true }).await;
    assert_eq!(app.state("online").await["autoConnect"], true);
    // A valid binding must not resolve as a different protocol.
    app.send(Command::Resolve {
        protocol: "udp".into(),
        id: id.clone(),
        key: tcp_binding["key"].as_str().unwrap().to_owned(),
        request: 0,
    })
    .await;
    app.until("protocol mismatch", |v| v["reason"] == "badCredentials")
        .await;
    let remote = app
        .activate(&tcp_binding, 1, tcp.local_addr().unwrap())
        .await;
    let udp_port = app
        .activate(&udp_binding, 2, udp.local_addr().unwrap())
        .await;
    assert_ne!(remote, udp_port);
    assert!(ports[2..].contains(&remote) && ports[2..].contains(&udp_port));
    timeout(LIMIT, async {
        tokio::join!(
            tcp_echo(&tcp, remote, 1),
            tcp_echo(&tcp, remote, 2),
            udp_echo(&udp, udp_port, 3),
            udp_echo(&udp, udp_port, 4),
        );
    })
    .await
    .expect("concurrent TCP/UDP echo timeout");
    app.until("traffic and ping", |v| {
        v["latency"].is_number()
            && ["up", "down"]
                .iter()
                .all(|k| v[k].as_u64().unwrap_or(0) >= 1_202_400)
    })
    .await;
    app.send(Command::Toggle {
        id: id.clone(),
        enabled: false,
    })
    .await;
    app.until("paused", |v| v["tunnels"][0]["status"] == "paused")
        .await;
    server.wait_for_pause(cookie, &id).await;
    server.stop();
    let retry = app.state("retry").await;
    assert!(matches!(retry["retryIn"].as_u64(), Some(1..=2)));
    server.start().await;
    app.send(Command::Connect).await;
    let restarted = app.state("trust").await;
    assert!(restarted["retryIn"].is_null());
    assert_eq!(restarted["pinned"], fingerprint);
    assert_ne!(restarted["challenge"], fingerprint);
    app.send(Command::Trust {
        fingerprint: restarted["challenge"].as_str().unwrap().to_owned(),
    })
    .await;
    app.until("resumed UDP", |v| {
        v["tunnels"][0]["status"] == "paused" && v["tunnels"][1]["status"] == "active"
    })
    .await;
    timeout(LIMIT, udp_echo(&udp, udp_port, 5))
        .await
        .expect("UDP restart timeout");
    // A local fixture temporarily owns the assigned TCP port. Only this
    // registration should be retried once the port is free again.
    let busy = TcpListener::bind((HOST, remote)).await.unwrap();
    app.send(Command::Toggle {
        id: id.clone(),
        enabled: true,
    })
    .await;
    let failed = app
        .until("TCP unavailable", |v| {
            v["tunnels"][0]["status"] == "rejected"
        })
        .await;
    assert_eq!(failed["tunnels"][1]["status"], "active");
    drop(busy);
    app.send(Command::RetryTunnel { id: id.clone() }).await;
    app.until("resumed TCP", |v| v["tunnels"][0]["status"] == "active")
        .await;
    app.send(Command::RetryTunnel { id: id.clone() }).await;
    assert_eq!(app.state("online").await["tunnels"][0]["status"], "active");
    tcp_echo(&tcp, remote, 6).await;
    let other = TcpListener::bind((HOST, 0)).await.unwrap();
    app.send(Command::Edit {
        id,
        name: "edited".into(),
        local: other.local_addr().unwrap(),
    })
    .await;
    app.until("edited TCP target", |v| {
        v["tunnels"][0]["name"] == "edited" && v["tunnels"][0]["status"] == "active"
    })
    .await;
    tcp_echo(&other, remote, 7).await;
    for (i, binding) in named.iter().enumerate() {
        let local = if binding["type"] == "sudp" {
            udp.local_addr().unwrap()
        } else {
            tcp.local_addr().unwrap()
        };
        assert_eq!(app.activate(binding, i as u32 + 3, local).await, 0);
    }
    // This also proves a shared listener works without a numeric route.
    timeout(LIMIT, async {
        let mut browser = TcpStream::connect((HOST, ports[4])).await.unwrap();
        browser
            .write_all(b"GET /app HTTP/1.1\r\nHost: example.test\r\nConnection: close\r\n\r\n")
            .await
            .unwrap();
        let (mut local, _) = tcp.accept().await.unwrap();
        let mut buf = [0; 2048];
        let n = local.read(&mut buf).await.unwrap();
        assert!(buf[..n].starts_with(b"GET /app "));
        local
            .write_all(b"HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nok")
            .await
            .unwrap();
        local.shutdown().await.unwrap();
        let mut result = String::new();
        browser.read_to_string(&mut result).await.unwrap();
        assert!(result.ends_with("ok"));
    })
    .await
    .unwrap();
    app.send(Command::Disconnect).await;
    app.state("offline").await;
    drop(app);
    task.await.unwrap();
    let (store, mut cfg) = Store::open(&server.dir).unwrap();
    assert!(cfg.connect_on_launch(None));
    assert!(!cfg.connect_on_launch(Some(false)));
    assert_eq!(cfg.tunnels.len(), 7);
    assert_eq!(
        cfg.tunnels[2].address(&HOST.to_string()),
        format!("http://example.test:{}/app", ports[4])
    );
    assert_eq!(cfg.tunnels[0].local, other.local_addr().unwrap());

    // A post-update boot reads the same profile, restores forwarding and never
    // reconnects again on another boot message after a manual disconnect.
    cfg.disable_update_checks = true;
    let (events, rx) = mpsc::unbounded_channel();
    let (tx, commands) = mpsc::channel(8);
    let mut app = Client { tx, rx };
    let actor = App::new(store, cfg, true, move |event| {
        let _ = events.send(event);
    });
    let task = tokio::spawn(actor.run(commands));
    app.send(Command::Boot).await;
    app.state("online").await;
    app.until("post-update forwarding", |v| {
        v["tunnels"][0]["status"] == "active" && v["tunnels"][1]["status"] == "active"
    })
    .await;
    tcp_echo(&other, remote, 8).await;
    app.send(Command::Disconnect).await;
    app.state("offline").await;
    app.send(Command::Boot).await;
    assert_eq!(
        app.until("second boot", |v| v["event"] == "state").await["status"],
        "offline"
    );
    drop(app);
    task.await.unwrap();
}
