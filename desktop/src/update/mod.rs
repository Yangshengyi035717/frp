// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
//! The desktop updater never executes releases. Only an explicit user action
//! can write a ZIP, and neither its path nor its URL comes from the webview.
mod http;
#[cfg(test)]
mod tests;

use serde::Deserialize;
use serde_json::{Value, json};
use sha2::{Digest, Sha256};
use std::{
    cmp::Ordering,
    fs,
    io::{Read, Write},
    os::windows::ffi::OsStrExt,
    path::{Path, PathBuf},
};
use tokio::task::JoinSet;
use windows_sys::Win32::UI::{Shell::ShellExecuteW, WindowsAndMessaging::SW_SHOWNORMAL};

const INVALID: &str = "updateInvalid";
const STORAGE: &str = "updateStorage";
const MAX_SIZE: usize = 64 * 1024 * 1024;
type Result<T> = std::result::Result<T, &'static str>;

fn request_error(error: http::Error) -> &'static str {
    match error {
        http::Error::Network => "updateNetwork",
        http::Error::RateLimited => "updateLimit",
        http::Error::Invalid => INVALID,
    }
}

// This fork's UI revision is numeric: ui.10 succeeds ui.9. Only the canonical
// decimal form is accepted because it is also used to construct the file name.
fn version(text: &str) -> Result<[u32; 4]> {
    let (core, ui) = text.split_once("-ui.").ok_or(INVALID)?;
    let mut parts = core.split('.');
    let mut number = || parts.next().ok_or(INVALID).and_then(decimal);
    let fields = [number()?, number()?, number()?, decimal(ui)?];
    if parts.next().is_some() {
        return Err(INVALID);
    }
    Ok(fields)
}
fn decimal(text: &str) -> Result<u32> {
    let n = text.parse::<u32>().map_err(|_| INVALID)?;
    if n.to_string() != text {
        return Err(INVALID);
    }
    Ok(n)
}

#[derive(Deserialize)]
struct Release {
    tag_name: String,
    draft: bool,
    prerelease: bool,
    assets: Vec<Asset>,
}
#[derive(Deserialize)]
struct Asset {
    name: String,
    state: String,
    size: usize,
    browser_download_url: String,
    digest: Option<String>,
}

#[derive(Clone, Debug)]
struct Package {
    name: String,
    path: String,
    size: usize,
    sha256: String,
}
#[derive(Debug)]
struct Info {
    latest: String,
    status: &'static str,
    package: Option<Package>,
}
fn compare(bytes: &[u8], installed: &str) -> Result<Info> {
    let release: Release = serde_json::from_slice(bytes).map_err(|_| INVALID)?;
    if release.draft || release.prerelease {
        return Err(INVALID);
    }
    let latest = release
        .tag_name
        .strip_prefix('v')
        .ok_or(INVALID)?
        .to_owned();
    let order = version(&latest)?.cmp(&version(installed)?);
    if order != Ordering::Greater {
        return Ok(Info {
            latest,
            status: if order == Ordering::Equal {
                "current"
            } else {
                "ahead"
            },
            package: None,
        });
    }
    let name = format!("frpc-desktop_{latest}_windows_amd64.zip");
    let path = format!("/Yangshengyi035717/frp/releases/download/v{latest}/{name}");
    let mut matches = release.assets.into_iter().filter(|a| a.name == name);
    let asset = matches.next().ok_or("updateMissing")?;
    if matches.next().is_some()
        || asset.state != "uploaded"
        || !(1..=MAX_SIZE).contains(&asset.size)
        || asset.browser_download_url != format!("https://github.com{path}")
    {
        return Err(INVALID);
    }
    let digest = asset
        .digest
        .as_deref()
        .and_then(|s| s.strip_prefix("sha256:"))
        .ok_or(INVALID)?;
    if digest.len() != 64 || !digest.bytes().all(|b| b.is_ascii_hexdigit()) {
        return Err(INVALID);
    }
    let package = Package {
        name,
        path,
        size: asset.size,
        sha256: digest.to_ascii_lowercase(),
    };
    Ok(Info {
        latest,
        status: "available",
        package: Some(package),
    })
}

impl Package {
    fn verified(&self, bytes: &[u8]) -> bool {
        bytes.len() == self.size && format!("{:x}", Sha256::digest(bytes)) == self.sha256
    }

    fn cached(&self, dir: &Path) -> bool {
        let Ok(file) = fs::File::open(dir.join(&self.name)) else {
            return false;
        };
        let mut bytes = Vec::new();
        file.take(self.size as u64 + 1)
            .read_to_end(&mut bytes)
            .is_ok()
            && self.verified(&bytes)
    }
}

fn save_verified(dir: &Path, package: &Package, bytes: &[u8]) -> Result<()> {
    if !package.verified(bytes) {
        return Err("updateMismatch");
    }
    fs::create_dir_all(dir).map_err(|_| STORAGE)?;
    let mut suffix = [0; 8];
    getrandom::fill(&mut suffix).map_err(|_| STORAGE)?;
    let temp = dir.join(format!("{:016x}.part", u64::from_le_bytes(suffix)));
    let mut f = fs::File::create_new(&temp).map_err(|_| STORAGE)?;
    let written = f.write_all(bytes).and_then(|_| f.sync_all());
    drop(f);
    if written
        .and_then(|_| fs::rename(&temp, dir.join(&package.name)))
        .is_err()
    {
        let _ = fs::remove_file(temp);
        return Err(STORAGE);
    }
    Ok(())
}

pub struct Updater {
    dir: PathBuf,
    tasks: JoinSet<Result<Info>>,
    info: Option<Info>,
    error: Option<&'static str>,
}
impl Updater {
    pub fn new(dir: PathBuf) -> Self {
        Self {
            dir,
            tasks: JoinSet::new(),
            info: None,
            error: None,
        }
    }
    pub fn busy(&self) -> bool {
        !self.tasks.is_empty()
    }
    pub fn auto_check(&mut self, enabled: bool) {
        if enabled {
            self.check();
        }
    }
    pub fn check(&mut self) {
        if self.busy() {
            return;
        }
        self.error = None;
        self.info = None;
        let dir = self.dir.clone();
        self.tasks.spawn_blocking(move || {
            let bytes = http::latest().map_err(request_error)?;
            let mut info = compare(&bytes, env!("CARGO_PKG_VERSION"))?;
            if info
                .package
                .as_ref()
                .is_some_and(|package| package.cached(&dir))
            {
                info.status = "ready";
            }
            Ok(info)
        });
    }
    pub fn download(&mut self, requested: &str) -> Result<()> {
        if self.busy() {
            return Ok(());
        }
        let info = self
            .info
            .as_ref()
            .filter(|i| i.status == "available" && i.latest == requested)
            .ok_or(INVALID)?;
        let package = info.package.clone().ok_or(INVALID)?;
        let latest = info.latest.clone();
        let dir = self.dir.clone();
        self.error = None;
        self.tasks.spawn_blocking(move || {
            let bytes = http::package(&package.path, package.size).map_err(request_error)?;
            save_verified(&dir, &package, &bytes)?;
            Ok(Info {
                latest,
                status: "ready",
                package: Some(package),
            })
        });
        Ok(())
    }
    pub async fn finish(&mut self) {
        match self.tasks.join_next().await {
            Some(Ok(Ok(info))) => self.info = Some(info),
            Some(Ok(Err(error))) => self.error = Some(error),
            _ => self.error = Some("updateNetwork"),
        }
    }
    pub fn open_folder(&self) -> Result<()> {
        if !self.info.as_ref().is_some_and(|i| i.status == "ready") || !self.dir.is_dir() {
            return Err(STORAGE);
        }
        let path: Vec<_> = self.dir.as_os_str().encode_wide().chain([0]).collect();
        // SAFETY: open the app-owned directory only, never an asset or a webview-supplied path.
        let result = unsafe {
            ShellExecuteW(
                std::ptr::null_mut(),
                windows_sys::w!("open"),
                path.as_ptr(),
                std::ptr::null(),
                std::ptr::null(),
                SW_SHOWNORMAL,
            )
        };
        if result as isize <= 32 {
            return Err(STORAGE);
        }
        Ok(())
    }
    pub fn snapshot(&self, auto: bool) -> Value {
        let info = self.info.as_ref();
        let package = info.and_then(|i| i.package.as_ref());
        let status = match (self.busy(), info) {
            (true, Some(_)) => "downloading",
            (true, None) => "checking",
            (false, Some(i)) => i.status,
            (false, None) if self.error.is_some() => "failed",
            _ => "idle",
        };
        json!({"auto":auto, "status":status, "latest":info.map(|i|&i.latest), "size":package.map(|p|p.size),
               "file":package.map(|p|&p.name), "error":self.error})
    }
}
