// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
use crate::config::Server;
use sha2::{Digest, Sha256};
use std::{
    future::poll_fn,
    io,
    sync::{Arc, OnceLock},
    task::Poll,
};
use tokio::{
    net::TcpStream,
    sync::{mpsc, oneshot},
};
use tokio_rustls::{
    TlsConnector,
    rustls::{
        self,
        client::danger::{HandshakeSignatureValid, ServerCertVerified, ServerCertVerifier},
        crypto::{self, ring},
        pki_types::{CertificateDer, ServerName, UnixTime},
    },
};
use tokio_util::{
    compat::{Compat, FuturesAsyncReadCompatExt, TokioAsyncReadCompatExt},
    task::AbortOnDropHandle,
};

#[derive(Debug)]
pub enum Failure {
    Trust(String),
    Login,
    Version,
    Network,
}
impl From<io::Error> for Failure {
    fn from(_: io::Error) -> Self {
        Self::Network
    }
}

// frps generates a fresh self-signed certificate on startup by default. Stop
// before sending login data unless the user has approved this exact peer.
#[derive(Debug)]
struct Pinned {
    expected: String,
    observed: OnceLock<String>,
    algorithms: crypto::WebPkiSupportedAlgorithms,
}
impl ServerCertVerifier for Pinned {
    fn verify_server_cert(
        &self,
        end: &CertificateDer<'_>,
        _: &[CertificateDer<'_>],
        _: &ServerName<'_>,
        _: &[u8],
        _: UnixTime,
    ) -> Result<ServerCertVerified, rustls::Error> {
        let fingerprint = format!("{:X}", Sha256::digest(end.as_ref()));
        if self.expected != fingerprint {
            let _ = self.observed.set(fingerprint);
            return Err(rustls::Error::InvalidCertificate(
                rustls::CertificateError::UnknownIssuer,
            ));
        }
        Ok(ServerCertVerified::assertion())
    }
    fn verify_tls12_signature(
        &self,
        msg: &[u8],
        cert: &CertificateDer<'_>,
        sig: &rustls::DigitallySignedStruct,
    ) -> Result<HandshakeSignatureValid, rustls::Error> {
        crypto::verify_tls12_signature(msg, cert, sig, &self.algorithms)
    }
    fn verify_tls13_signature(
        &self,
        msg: &[u8],
        cert: &CertificateDer<'_>,
        sig: &rustls::DigitallySignedStruct,
    ) -> Result<HandshakeSignatureValid, rustls::Error> {
        crypto::verify_tls13_signature(msg, cert, sig, &self.algorithms)
    }
    fn supported_verify_schemes(&self) -> Vec<rustls::SignatureScheme> {
        self.algorithms.supported_schemes()
    }
}

pub type Stream = Compat<yamux::Stream>;
type Request = oneshot::Sender<Stream>;
pub struct Mux {
    tx: mpsc::Sender<Request>,
    _driver: AbortOnDropHandle<()>,
}
impl Mux {
    pub async fn connect(cfg: &Server) -> Result<Self, Failure> {
        let peer = ServerName::try_from(cfg.host.clone()).map_err(|_| Failure::Network)?;
        #[expect(
            deprecated,
            reason = "This Windows build uses the ring TLS 1.2/1.3 provider without post-quantum groups"
        )]
        let provider = ring::default_provider();
        let pin = Arc::new(Pinned {
            expected: cfg.fingerprint.clone(),
            observed: OnceLock::new(),
            algorithms: provider.signature_verification_algorithms,
        });
        let tls = rustls::ClientConfig::builder_with_provider(Arc::new(provider))
            .with_safe_default_protocol_versions()
            .map_err(|_| Failure::Network)?
            .dangerous()
            .with_custom_certificate_verifier(pin.clone())
            .with_no_client_auth();
        let socket = TcpStream::connect((cfg.host.as_str(), cfg.port)).await?;
        socket.set_nodelay(true)?;
        let tls = TlsConnector::from(Arc::new(tls))
            .connect(peer, socket)
            .await
            .map_err(|_| {
                pin.observed
                    .get()
                    .cloned()
                    .map(Failure::Trust)
                    .unwrap_or(Failure::Network)
            })?;
        let mut mux =
            yamux::Connection::new(tls.compat(), yamux::Config::default(), yamux::Mode::Client);
        let (tx, mut rx) = mpsc::channel::<Request>(64);
        // Continuously drive socket I/O even while waiting for new-stream credit.
        let task = tokio::spawn(async move {
            let mut pending = None;
            poll_fn(move |cx| {
                loop {
                    if pending.is_none() {
                        match rx.poll_recv(cx) {
                            Poll::Ready(Some(req)) => pending = Some(req),
                            Poll::Ready(None) => return Poll::Ready(()),
                            Poll::Pending => {}
                        }
                    }
                    if pending.as_ref().is_some_and(Request::is_closed) {
                        pending = None;
                        continue;
                    }
                    if pending.is_some() {
                        match mux.poll_new_outbound(cx) {
                            Poll::Ready(Ok(stream)) => {
                                let _ = pending.take().unwrap().send(stream.compat());
                                continue;
                            }
                            Poll::Ready(Err(_)) => return Poll::Ready(()),
                            Poll::Pending => {}
                        }
                    }
                    match mux.poll_next_inbound(cx) {
                        Poll::Ready(Some(Ok(unexpected))) => drop(unexpected),
                        Poll::Ready(_) => return Poll::Ready(()),
                        Poll::Pending => return Poll::Pending,
                    }
                }
            })
            .await;
        });
        Ok(Self {
            tx,
            _driver: AbortOnDropHandle::new(task),
        })
    }
    pub async fn open(&self) -> io::Result<Stream> {
        let (tx, rx) = oneshot::channel();
        self.tx
            .send(tx)
            .await
            .map_err(|_| io::ErrorKind::BrokenPipe)?;
        rx.await.map_err(|_| io::ErrorKind::BrokenPipe.into())
    }
}
