// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
//! FRP v1 framing and token authentication. Only the control stream switches to
//! encrypted frames after login. The entire yamux transport is protected by TLS.
use aes::{Aes128, cipher::KeyIvInit};
use cfb_mode::{BufDecryptor, BufEncryptor};
use md5::{Digest, Md5};
use serde_json::{Value, json};
use std::{
    io,
    time::{SystemTime, UNIX_EPOCH},
};
use tokio::io::{AsyncRead, AsyncReadExt, AsyncWrite, AsyncWriteExt};

pub type Frame = (u8, Value);
// golib/msg/json's v1 reader limits the JSON payload, excluding the header.
pub(crate) const MAX_FRAME: usize = 10_240;

pub fn auth(token: &str) -> Value {
    let now = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default()
        .as_secs();
    let hash = Md5::new()
        .chain_update(token.as_bytes())
        .chain_update(now.to_string())
        .finalize();
    json!({"timestamp":now,"privilege_key":format!("{hash:x}")})
}

pub(crate) fn pack(kind: u8, data: &Value) -> io::Result<Vec<u8>> {
    let mut frame = vec![0; 9];
    serde_json::to_writer(&mut frame, data)?;
    let length = frame.len() - 9;
    if length > MAX_FRAME {
        return Err(io::ErrorKind::InvalidInput.into());
    }
    frame[0] = kind;
    frame[1..9].copy_from_slice(&(length as u64).to_be_bytes());
    Ok(frame)
}

pub async fn write(w: &mut (impl AsyncWrite + Unpin), kind: u8, data: &Value) -> io::Result<()> {
    w.write_all(&pack(kind, data)?).await?;
    w.flush().await
}

pub async fn read(
    r: &mut (impl AsyncRead + Unpin),
    mut cipher: Option<&mut BufDecryptor<Aes128>>,
) -> io::Result<Frame> {
    let mut header = [0u8; 9];
    r.read_exact(&mut header).await?;
    if let Some(c) = cipher.as_mut() {
        c.decrypt(&mut header)
    }
    let len = u64::from_be_bytes(header[1..].try_into().unwrap());
    if len > MAX_FRAME as u64 {
        return Err(io::ErrorKind::InvalidData.into());
    }
    let mut payload = vec![0; len as usize];
    r.read_exact(&mut payload).await?;
    if let Some(c) = cipher {
        c.decrypt(&mut payload)
    }
    let value: Value = serde_json::from_slice(&payload)?;
    if !value.is_object() {
        return Err(io::ErrorKind::InvalidData.into());
    }
    Ok((header[0], value))
}

pub fn control_key(token: &str) -> [u8; 16] {
    let mut key = [0; 16];
    pbkdf2::pbkdf2_hmac::<sha1::Sha1>(token.as_bytes(), b"frp", 64, &mut key);
    key
}

pub struct Writer<W> {
    tx: W,
    cipher: BufEncryptor<Aes128>,
}
impl<W: AsyncWrite + Unpin> Writer<W> {
    pub async fn new(mut tx: W, key: [u8; 16]) -> io::Result<Self> {
        let mut iv = [0; 16];
        getrandom::fill(&mut iv).map_err(|_| io::ErrorKind::Other)?;
        tx.write_all(&iv).await?;
        Ok(Self {
            tx,
            cipher: BufEncryptor::new(&key.into(), &iv.into()),
        })
    }
    pub async fn send(&mut self, kind: u8, data: &Value) -> io::Result<()> {
        let mut frame = pack(kind, data)?;
        self.cipher.encrypt(&mut frame);
        self.tx.write_all(&frame).await?;
        self.tx.flush().await
    }
}

pub async fn reader(
    r: &mut (impl AsyncRead + Unpin),
    key: [u8; 16],
) -> io::Result<BufDecryptor<Aes128>> {
    let mut iv = [0; 16];
    r.read_exact(&mut iv).await?;
    Ok(BufDecryptor::new(&key.into(), &iv.into()))
}

#[cfg(test)]
mod tests {
    use super::*;
    #[tokio::test]
    async fn separate_frames_preserve_stream_position() {
        let (w, mut r) = tokio::io::duplex(512);
        let key = control_key("test");
        let mut writer = Writer::new(w, key).await.unwrap();
        let mut cipher = reader(&mut r, key).await.unwrap();
        for n in [1, 31, 15, 64] {
            let data = json!({"key":"a".repeat(n)});
            writer.send(b't', &data).await.unwrap();
            assert_eq!(read(&mut r, Some(&mut cipher)).await.unwrap(), (b't', data));
        }
    }
    #[tokio::test]
    async fn reject_oversize_before_allocating() {
        let bytes = [0xff; 9];
        assert!(read(&mut bytes.as_slice(), None).await.is_err());
    }

    #[tokio::test]
    async fn legacy_json_limit_excludes_the_nine_byte_header() {
        let data = json!({"x":"a".repeat(MAX_FRAME - 8)});
        let frame = pack(b'u', &data).unwrap();
        assert_eq!(frame.len(), 9 + MAX_FRAME);
        assert_eq!(
            read(&mut frame.as_slice(), None).await.unwrap(),
            (b'u', data)
        );
        assert!(pack(b'u', &json!({"x":"a".repeat(MAX_FRAME - 7)})).is_err());
    }
}
