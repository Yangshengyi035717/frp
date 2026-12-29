// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
//! Work streams can only reach a configured, enabled loopback endpoint. The
//! server supplies a proxy name, never the local socket address.
use crate::{transport::Mux, wire};
use base64::{Engine, engine::general_purpose::STANDARD};
use serde::{Deserialize, Serialize};
use serde_json::{Value, json};
use std::{
    collections::HashMap,
    io,
    net::{IpAddr, SocketAddr},
    num::NonZeroU16,
    sync::{
        Arc, RwLock,
        atomic::{AtomicU64, Ordering::Relaxed},
    },
    time::Duration,
};
use tokio::{
    io::{AsyncRead, AsyncReadExt, AsyncWrite, AsyncWriteExt},
    net::{TcpStream, UdpSocket},
    sync::{Semaphore, mpsc},
    task::JoinSet,
    time::{interval, timeout},
};
use tokio_util::sync::CancellationToken;

#[derive(Default)]
pub struct Traffic {
    pub up: AtomicU64,
    pub down: AtomicU64,
}
#[derive(Clone)]
pub struct Route {
    pub local: SocketAddr,
    pub udp: bool,
    pub cancel: CancellationToken,
}
pub type Routes = Arc<RwLock<HashMap<String, Route>>>;

async fn pump(
    mut src: impl AsyncRead + Unpin,
    mut dst: impl AsyncWrite + Unpin,
    count: &AtomicU64,
) -> io::Result<()> {
    let mut buf = vec![0; 32 * 1024];
    loop {
        let n = src.read(&mut buf).await?;
        if n == 0 {
            return dst.shutdown().await;
        }
        dst.write_all(&buf[..n]).await?;
        count.fetch_add(n as u64, Relaxed);
    }
}
async fn tcp(
    stream: impl AsyncRead + AsyncWrite + Unpin,
    addr: SocketAddr,
    traffic: &Traffic,
) -> io::Result<()> {
    let local = timeout(Duration::from_secs(5), TcpStream::connect(addr)).await??;
    local.set_nodelay(true)?;
    let (a, b) = tokio::io::split(stream);
    let (c, d) = local.into_split();
    tokio::try_join!(pump(a, d, &traffic.down), pump(c, b, &traffic.up))?;
    Ok(())
}

// Bound the total number of connected UDP sockets across all tunnels, not only
// the number of remote endpoints per tunnel.
static UDP_SLOTS: Semaphore = Semaphore::const_new(1024);

#[derive(Clone, Hash, Eq, PartialEq, Serialize, Deserialize)]
struct Endpoint {
    #[serde(rename = "IP")]
    ip: IpAddr,
    #[serde(rename = "Port")]
    port: NonZeroU16,
    #[serde(rename = "Zone", default)]
    zone: String,
}

fn reply(remote: &Endpoint, data: &[u8]) -> Option<Vec<u8>> {
    // The exact limit also depends on the address, zone and base64 padding.
    if data.len() > wire::MAX_FRAME * 3 / 4 {
        return None;
    }
    wire::pack(b'u', &json!({"r": remote, "c": STANDARD.encode(data)})).ok()
}

// Each remote endpoint gets its own connected local UDP socket. Replies retain
// the source endpoint supplied by frps; idle peers expire after 30 seconds.
async fn peer(
    local: SocketAddr,
    remote: Endpoint,
    mut datagrams: mpsc::Receiver<Vec<u8>>,
    out: mpsc::Sender<(Vec<u8>, usize)>,
    traffic: Arc<Traffic>,
) -> io::Result<()> {
    let sock = UdpSocket::bind(if local.is_ipv4() {
        "127.0.0.1:0"
    } else {
        "[::1]:0"
    })
    .await?;
    sock.connect(local).await?;
    let mut buf = vec![0; 65536];
    loop {
        tokio::select! {
            _ = tokio::time::sleep(Duration::from_secs(30)) => return Ok(()),
            data = datagrams.recv() => {
                let Some(packet) = data else { return Ok(()) };
                let n = sock.send(&packet).await?;
                traffic.down.fetch_add(n as u64, Relaxed);
            }
            result = sock.recv(&mut buf) => {
                let n = result?;
                // Discard only the oversized datagram, not the whole work stream.
                let Some(frame) = reply(&remote, &buf[..n]) else { continue };
                if out.send((frame, n)).await.is_err() {
                    return Ok(());
                }
            }
        }
    }
}

async fn udp(
    stream: impl AsyncRead + AsyncWrite + Unpin,
    addr: SocketAddr,
    traffic: Arc<Traffic>,
) -> io::Result<()> {
    let (mut r, mut w) = tokio::io::split(stream);
    let (out, mut replies) = mpsc::channel(128);
    let mut peers = HashMap::<Endpoint, mpsc::Sender<Vec<u8>>>::new();
    let mut workers = JoinSet::new();
    let recv = async {
        loop {
            let (kind, mut packet) = wire::read(&mut r, None).await?;
            if kind != b'u' {
                continue;
            }
            let Ok(mut src) = serde_json::from_value::<Endpoint>(packet["r"].take()) else {
                continue;
            };
            src.ip = src.ip.to_canonical();
            // Go omits the content field for empty UDP datagrams.
            let content = match packet.get("c") {
                Some(Value::String(s)) => s.as_str(),
                None => "",
                _ => continue,
            };
            let Ok(data) = STANDARD.decode(content) else {
                continue;
            };
            while workers.try_join_next().is_some() {}
            if peers.get(&src).is_none_or(mpsc::Sender::is_closed) {
                peers.retain(|_, tx| !tx.is_closed());
                if peers.len() >= 256 {
                    continue;
                }
                let Ok(permit) = UDP_SLOTS.try_acquire() else {
                    continue;
                };
                let (tx, rx) = mpsc::channel(16);
                peers.insert(src.clone(), tx);
                let worker = peer(addr, src.clone(), rx, out.clone(), traffic.clone());
                workers.spawn(async move {
                    let _slot = permit;
                    worker.await
                });
            }
            // Let the peer drain a burst instead of dropping packet 17.
            let _ = peers[&src].send(data).await;
        }
    };
    let send = async {
        let mut tick = interval(Duration::from_secs(25));
        tick.tick().await;
        loop {
            tokio::select! {
                Some((frame, n)) = replies.recv() => {
                    w.write_all(&frame).await?;
                    w.flush().await?;
                    traffic.up.fetch_add(n as u64, Relaxed);
                }
                _ = tick.tick() => wire::write(&mut w, b'h', &json!({})).await?,
            }
        }
    };
    tokio::select! {
        result = recv => result,
        result = send => result,
    }
}

pub async fn work(
    mux: Arc<Mux>,
    auth: Value,
    routes: Routes,
    traffic: Arc<Traffic>,
) -> Option<String> {
    let start = async {
        let mut stream = mux.open().await?;
        wire::write(&mut stream, b'w', &auth).await?;
        let (kind, request) = wire::read(&mut stream, None).await?;
        if kind != b's' || request.get("error").is_some() {
            return Err(io::ErrorKind::InvalidData.into());
        }
        Ok::<_, io::Error>((stream, request))
    };
    let (stream, request) = timeout(Duration::from_secs(15), start).await.ok()?.ok()?;
    let name = request["proxy_name"].as_str()?;
    let route = routes.read().ok()?.get(name)?.clone();
    if !route.local.ip().is_loopback() {
        return None;
    }
    let relay = async {
        if route.udp {
            udp(stream, route.local, traffic).await
        } else {
            tcp(stream, route.local, &traffic).await
        }
    };
    tokio::select! {
        biased;
        _ = route.cancel.cancelled() => None,
        result = relay => result.err().map(|_| name.to_owned()),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use tokio::{io::duplex, net::TcpListener};

    #[tokio::test]
    async fn tcp_fin_allows_a_final_reply() {
        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let (stream, mut client) = duplex(4096);
        let traffic = Traffic::default();
        let local = async {
            let (mut socket, _) = listener.accept().await.unwrap();
            let mut request = Vec::new();
            socket.read_to_end(&mut request).await.unwrap();
            assert!(request == vec![42; 70_000]);
            socket.write_all(b"ok").await.unwrap();
            socket.shutdown().await.unwrap();
        };
        let remote = async {
            client.write_all(&vec![42; 70_000]).await.unwrap();
            client.shutdown().await.unwrap();
            let mut response = Vec::new();
            client.read_to_end(&mut response).await.unwrap();
            assert_eq!(response, b"ok");
        };
        let pipe = tcp(stream, listener.local_addr().unwrap(), &traffic);
        timeout(Duration::from_secs(5), async {
            tokio::join!(pipe, local, remote).0.unwrap();
        })
        .await
        .unwrap();
        assert_eq!(traffic.down.load(Relaxed), 70_000);
        assert_eq!(traffic.up.load(Relaxed), 2);
    }

    #[tokio::test]
    async fn udp_oversized_reply_does_not_break_the_stream() {
        let socket = UdpSocket::bind("127.0.0.1:0").await.unwrap();
        let traffic = Arc::<Traffic>::default();
        let (stream, mut client) = duplex(4096);
        let remote = json!({"IP":"fe80::1", "Port":4444, "Zone":"test"});
        let exchange = async {
            wire::write(&mut client, b'u', &json!({"r":remote,"c":"AQ=="}))
                .await
                .unwrap();
            let mut buf = [0; 2];
            let (n, peer) = socket.recv_from(&mut buf).await.unwrap();
            assert_eq!(&buf[..n], &[1]);
            // The larger packet's base64 content alone fills the v1 frame, leaving
            // no space for the JSON envelope. The smaller packet must still fit.
            socket.send_to(&vec![9; 7680], peer).await.unwrap();
            socket.send_to(&vec![7; 7500], peer).await.unwrap();
            let (kind, data) = wire::read(&mut client, None).await.unwrap();
            assert_eq!(kind, b'u');
            assert_eq!(data["r"], remote);
            assert!(STANDARD.decode(data["c"].as_str().unwrap()).unwrap() == vec![7; 7500]);
        };
        let pipe = udp(stream, socket.local_addr().unwrap(), traffic.clone());
        timeout(Duration::from_secs(5), async {
            tokio::select! {
                _ = exchange => (),
                result = pipe => panic!("UDP relay closed early: {result:?}"),
            }
        })
        .await
        .unwrap();
        assert_eq!(traffic.down.load(Relaxed), 1);
        assert_eq!(traffic.up.load(Relaxed), 7500);
    }
}
