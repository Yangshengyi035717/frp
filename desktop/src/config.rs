// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
use serde::{Deserialize, Serialize};
use std::{
    fs,
    io::{self, Write},
    net::{IpAddr, SocketAddr},
    os::windows::{ffi::OsStrExt, fs::OpenOptionsExt},
    path::{Path, PathBuf},
    ptr,
};
use windows_sys::Win32::{
    Foundation::LocalFree,
    Security::Cryptography::{
        CRYPT_INTEGER_BLOB, CRYPTPROTECT_UI_FORBIDDEN, CryptProtectData, CryptUnprotectData,
    },
    Storage::FileSystem::{MOVEFILE_REPLACE_EXISTING, MOVEFILE_WRITE_THROUGH, MoveFileExW},
};

#[derive(Clone, Serialize, Deserialize, Default)]
pub struct Config {
    pub server: Server,
    pub tunnels: Vec<Tunnel>,
    pub language: String,
    pub dark: bool,
    #[serde(default)]
    pub disable_update_checks: bool,
    #[serde(default)]
    pub auto_connect: bool,
}

#[derive(Clone, Serialize, Deserialize, Default)]
pub struct Server {
    pub host: String,
    pub port: u16,
    pub token: String,
    pub fingerprint: String,
}

#[derive(Clone, Serialize, Deserialize)]
pub struct Tunnel {
    pub name: String,
    pub protocol: String,
    pub local: SocketAddr,
    pub remote: u16,
    #[serde(default)]
    pub target: Target,
    pub id: String,
    pub key: String,
    pub enabled: bool,
}

/// Metadata returned by frps. Older profiles contain only the numeric port.
#[derive(Clone, Default, Serialize, Deserialize)]
#[serde(default)]
pub struct Target {
    pub domain: String,
    pub path: String,
    pub service_name: String,
    pub entry_port: u16,
}

impl Tunnel {
    pub fn valid_target(&self) -> bool {
        let t = &self.target;
        match self.protocol.as_str() {
            "tcp" | "udp" => {
                self.remote != 0
                    && t.entry_port == 0
                    && t.domain.is_empty()
                    && t.path.is_empty()
                    && t.service_name.is_empty()
            }
            "http" | "https" | "tcpmux" => {
                self.remote == 0
                    && t.entry_port != 0
                    && t.service_name.is_empty()
                    && valid_host(&t.domain)
                    && t.domain.parse::<IpAddr>().is_err()
                    && if self.protocol == "http" {
                        t.path.starts_with('/')
                            && t.path.len() <= 256
                            && t.path
                                .bytes()
                                .all(|c| c.is_ascii_alphanumeric() || b"/-_.~".contains(&c))
                    } else {
                        t.path.is_empty()
                    }
            }
            "stcp" | "sudp" => {
                self.remote == 0
                    && t.entry_port == 0
                    && t.domain.is_empty()
                    && t.path.is_empty()
                    && (1..=64).contains(&t.service_name.len())
                    && t.service_name
                        .bytes()
                        .all(|b| b.is_ascii_alphanumeric() || b"-_.".contains(&b))
            }
            _ => false,
        }
    }
    pub fn wire_address(&self) -> String {
        let t = &self.target;
        match self.protocol.as_str() {
            "tcp" | "udp" => format!(":{}", self.remote),
            "tcpmux" => format!("{}:{}", t.domain, t.entry_port),
            "http" | "https" => {
                let standard = matches!(
                    (self.protocol.as_str(), t.entry_port),
                    ("http", 80) | ("https", 443)
                );
                let port = if standard {
                    String::new()
                } else {
                    format!(":{}", t.entry_port)
                };
                format!("{}://{}{}{}", self.protocol, t.domain, port, t.path)
            }
            _ => t.service_name.clone(),
        }
    }
    pub fn address(&self, host: &str) -> String {
        if self.remote == 0 {
            self.wire_address()
        } else if host.contains(':') {
            format!("[{host}]:{}", self.remote)
        } else {
            format!("{host}:{}", self.remote)
        }
    }
}

pub fn valid_host(host: &str) -> bool {
    host.parse::<IpAddr>().is_ok()
        || (host.len() <= 253
            && host.split('.').all(|label| {
                (1..=63).contains(&label.len())
                    && !label.starts_with('-')
                    && !label.ends_with('-')
                    && label
                        .bytes()
                        .all(|b| b.is_ascii_alphanumeric() || b == b'-')
            }))
}

pub fn valid_credentials(protocol: &str, id: &str, key: &str) -> bool {
    matches!(
        protocol,
        "tcp" | "udp" | "http" | "https" | "tcpmux" | "stcp" | "sudp"
    ) && id.len() == 32
        && key.len() == 64
        && id
            .bytes()
            .chain(key.bytes())
            .all(|b| b.is_ascii_hexdigit() && !b.is_ascii_uppercase())
}

impl Config {
    // An updater restart restores the previous session's intent, even if the
    // preference for a normal launch is different.
    pub fn connect_on_launch(&self, resume_after_update: Option<bool>) -> bool {
        !self.server.host.is_empty()
            && resume_after_update
                .unwrap_or(self.auto_connect && !self.server.fingerprint.is_empty())
    }

    pub fn valid(&self) -> bool {
        let s = &self.server;
        let empty = s.host.is_empty()
            && s.token.is_empty()
            && self.tunnels.is_empty()
            && s.port == 0
            && s.fingerprint.is_empty();
        matches!(self.language.as_str(), "" | "zh-CN" | "en" | "ja")
            && (empty
                || (valid_host(&s.host)
                    && s.port != 0
                    && !s.token.is_empty()
                    && s.token.len() <= 4096))
            && self.tunnels.len() <= 128
            && self.tunnels.iter().enumerate().all(|(i, t)| {
                valid_credentials(&t.protocol, &t.id, &t.key)
                    && t.valid_target()
                    && (t.target.service_name.is_empty() || t.target.service_name == t.name)
                    && t.local.port() != 0
                    && t.local.ip().is_loopback()
                    && (1..=64).contains(&t.name.len())
                    && t.name
                        .chars()
                        .all(|ch| ch.is_alphanumeric() || "-_ .".contains(ch))
                    && self.tunnels[..i].iter().all(|u| {
                        t.id != u.id && (t.remote == 0 || t.remote != u.remote) && t.name != u.name
                    })
            })
    }
}

// User-scoped Windows DPAPI. No fallback to plaintext, including on first run.
fn protect(data: &[u8], encrypt: bool) -> io::Result<Vec<u8>> {
    if data.is_empty() || data.len() > 2_000_000 {
        return Err(io::ErrorKind::InvalidData.into());
    }
    let input = CRYPT_INTEGER_BLOB {
        cbData: data.len() as u32,
        pbData: data.as_ptr().cast_mut(),
    };
    let mut out = CRYPT_INTEGER_BLOB::default();
    // SAFETY: input is valid for the synchronous call, and the OS-allocated
    // output is copied before being erased and freed with LocalFree.
    unsafe {
        let ok = if encrypt {
            CryptProtectData(
                &input,
                ptr::null(),
                ptr::null(),
                ptr::null(),
                ptr::null(),
                CRYPTPROTECT_UI_FORBIDDEN,
                &mut out,
            )
        } else {
            CryptUnprotectData(
                &input,
                ptr::null_mut(),
                ptr::null(),
                ptr::null(),
                ptr::null(),
                CRYPTPROTECT_UI_FORBIDDEN,
                &mut out,
            )
        };
        if ok == 0 || out.pbData.is_null() {
            return Err(io::Error::last_os_error());
        }
        let slice = std::slice::from_raw_parts_mut(out.pbData, out.cbData as usize);
        let bytes = slice.to_vec();
        slice.fill(0);
        LocalFree(out.pbData.cast());
        Ok(bytes)
    }
}

pub struct Store {
    path: PathBuf,
    _lock: fs::File,
}
impl Store {
    pub fn open(dir: &Path) -> io::Result<(Self, Config)> {
        fs::create_dir_all(dir)?;
        let lock = fs::OpenOptions::new()
            .write(true)
            .create(true)
            .truncate(false)
            .share_mode(0)
            .open(dir.join("app.lock"))?;
        let path = dir.join("profile.dpapi");
        let settings: Config = match fs::read(&path) {
            Ok(data) => serde_json::from_slice(&protect(&data, false)?)?,
            Err(e) if e.kind() == io::ErrorKind::NotFound => Config::default(),
            Err(e) => return Err(e),
        };
        if !settings.valid() {
            return Err(io::ErrorKind::InvalidData.into());
        }
        Ok((Self { path, _lock: lock }, settings))
    }
    pub fn updates_dir(&self) -> PathBuf {
        self.path.with_file_name("updates")
    }
    pub fn save(&self, config: &Config) -> io::Result<()> {
        if !config.valid() {
            return Err(io::ErrorKind::InvalidData.into());
        }
        let temp = self.path.with_extension("next");
        let data = protect(&serde_json::to_vec(config)?, true)?;
        let mut f = fs::File::create(&temp)?;
        f.write_all(&data)?;
        f.sync_all()?;
        drop(f);
        fn wide(path: &Path) -> Vec<u16> {
            path.as_os_str().encode_wide().chain([0]).collect()
        }
        // SAFETY: both paths are NUL terminated and live throughout MoveFileExW.
        if unsafe {
            MoveFileExW(
                wide(&temp).as_ptr(),
                wide(&self.path).as_ptr(),
                MOVEFILE_REPLACE_EXISTING | MOVEFILE_WRITE_THROUGH,
            )
        } == 0
        {
            return Err(io::Error::last_os_error());
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn dpapi_roundtrip() {
        let secret = b"unit test value";
        let mut blob = protect(secret, true).unwrap();
        assert!(!blob.windows(secret.len()).any(|part| part == secret));
        assert_eq!(protect(&blob, false).unwrap(), secret);
        blob[0] ^= 1;
        assert!(protect(&blob, false).is_err());
    }
    #[test]
    fn validation() {
        assert!(valid_host("frps.example.net") && valid_host("::1"));
        assert!(!valid_host("http://host:7001") && !valid_host(""));
        assert!(valid_credentials("tcp", &"a".repeat(32), &"b".repeat(64)));
        assert!(!valid_credentials("tcp", &"x".repeat(32), &"b".repeat(64)));
    }

    #[test]
    fn old_profiles_enable_checks_and_saved_opt_out_survives() {
        let mut cfg: Config = serde_json::from_value(serde_json::json!({
            "server": Server::default(), "language": "ja", "dark": true, "tunnels": []
        }))
        .unwrap();
        assert!(!cfg.disable_update_checks && !cfg.auto_connect && cfg.valid());
        cfg.disable_update_checks = true;
        let restored: Config = serde_json::from_slice(&serde_json::to_vec(&cfg).unwrap()).unwrap();
        assert!(restored.disable_update_checks && restored.dark && restored.language == "ja");
    }

    #[test]
    fn startup_requires_an_opt_in_and_a_trusted_server_unless_resuming() {
        let mut cfg = Config::default();
        assert!(!cfg.connect_on_launch(Some(true)));
        cfg.server.host = "example.test".into();
        cfg.auto_connect = true;
        assert!(!cfg.connect_on_launch(None));
        cfg.server.fingerprint = "A".repeat(64);
        assert!(cfg.connect_on_launch(None));
        assert!(!cfg.connect_on_launch(Some(false)));
        cfg.auto_connect = false;
        assert!(!cfg.connect_on_launch(None));
        assert!(cfg.connect_on_launch(Some(true)));
    }
    #[test]
    fn displays_old_profiles_and_shared_listener_addresses() {
        let mut route: Tunnel = serde_json::from_value(serde_json::json!({
            "protocol":"tcp", "name":"docs", "local":"127.0.0.1:8080", "remote":7111,
            "id":"a".repeat(32),"key":"b".repeat(64), "enabled":true,
        }))
        .unwrap();
        assert!(route.valid_target());
        assert_eq!(route.address("::1"), "[::1]:7111");
        route.remote = 0;
        route.protocol = "https".into();
        route.target = Target {
            domain: "site.example".into(),
            entry_port: 443,
            ..Default::default()
        };
        assert!(route.valid_target());
        assert_eq!(route.address("unused"), "https://site.example");
        route.protocol = "http".into();
        assert!(!route.valid_target());
        route.target.entry_port = 8080;
        route.target.path = "/app".into();
        assert!(route.valid_target());
        assert_eq!(route.address("unused"), "http://site.example:8080/app");
        route.protocol = "stcp".into();
        route.target = Target {
            service_name: "docs".into(),
            ..Default::default()
        };
        assert!(route.valid_target());
        assert_eq!(route.address("unused"), "docs");
    }

    #[test]
    fn only_unique_loopback_routes_can_be_saved() {
        let tunnel = Tunnel {
            name: "local".into(),
            protocol: "tcp".into(),
            local: "127.0.0.1:8080".parse().unwrap(),
            remote: 7002,
            target: Target::default(),
            id: "0".repeat(32),
            key: "1".repeat(64),
            enabled: true,
        };
        let mut config = Config {
            server: Server {
                host: "frps.example.org".into(),
                port: 7000,
                token: "fixture".into(),
                ..Default::default()
            },
            tunnels: vec![tunnel.clone()],
            ..Default::default()
        };
        assert!(config.valid());
        config.tunnels[0].local = "192.0.2.1:8080".parse().unwrap();
        assert!(!config.valid());
        config.tunnels[0].local = "[::1]:8080".parse().unwrap();
        assert!(config.valid());
        config.tunnels.push(Tunnel {
            name: "duplicate".into(),
            protocol: "udp".into(),
            id: "2".repeat(32),
            ..tunnel
        });
        assert!(!config.valid());
        config.tunnels[1].remote += 1;
        assert!(config.valid());
        config.tunnels[1].id = config.tunnels[0].id.clone();
        assert!(!config.valid());
    }
}
