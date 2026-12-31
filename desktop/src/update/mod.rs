// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
//! Check in the background. Download and restart are separate, explicit choices.
//! The webview supplies a version only, never a path, command or download URL.
mod http;
mod install;
pub(crate) use install::{RESUME, UPDATED};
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
    time::{Duration, Instant},
};
use tokio::{sync::watch, task::JoinSet};
use windows_sys::Win32::UI::{Shell::ShellExecuteW, WindowsAndMessaging::SW_SHOWNORMAL};

const INVALID: &str = "updateInvalid";
const STORAGE: &str = "updateStorage";
const CANCELLED: &str = "updateCancelled";
const MAX_SIZE: usize = 64 * 1024 * 1024;
type Result<T> = std::result::Result<T, &'static str>;

fn request_error(error: http::Error) -> &'static str {
    match error {
        http::Error::Network => "updateNetwork",
        http::Error::RateLimited => "updateLimit",
        http::Error::Invalid => INVALID,
        http::Error::Cancelled => CANCELLED,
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

    fn cached(&self, dir: &Path) -> Option<Vec<u8>> {
        let file = fs::File::open(dir.join(&self.name)).ok()?;
        let mut bytes = Vec::new();
        file.take(self.size as u64 + 1)
            .read_to_end(&mut bytes)
            .ok()?;
        self.verified(&bytes).then_some(bytes)
    }

    fn unpacked_dir(&self, dir: &Path) -> PathBuf {
        dir.join(self.name.trim_end_matches(".zip"))
    }
}

fn save_verified(dir: &Path, package: &Package, bytes: &[u8]) -> Result<()> {
    if !package.verified(bytes) {
        return Err("updateMismatch");
    }
    write_atomic(dir, &package.name, bytes)
}

fn nonce() -> Result<String> {
    let mut suffix = [0; 8];
    getrandom::fill(&mut suffix).map_err(|_| STORAGE)?;
    Ok(format!("{:016x}", u64::from_le_bytes(suffix)))
}

fn write_atomic(dir: &Path, name: &str, bytes: &[u8]) -> Result<()> {
    fs::create_dir_all(dir).map_err(|_| STORAGE)?;
    let temp = dir.join(format!("{}.part", nonce()?));
    let mut f = fs::File::create_new(&temp).map_err(|_| STORAGE)?;
    let written = f.write_all(bytes).and_then(|_| f.sync_all());
    drop(f);
    if written
        .and_then(|_| fs::rename(&temp, dir.join(name)))
        .is_err()
    {
        let _ = fs::remove_file(temp);
        return Err(STORAGE);
    }
    Ok(())
}

#[derive(Clone, Copy, Default)]
struct Progress {
    stage: &'static str,
    received: usize,
    speed: u64,
}

impl Progress {
    fn stage(stage: &'static str, received: usize) -> Self {
        Self {
            stage,
            received,
            speed: 0,
        }
    }

    fn leave_download(&mut self, stage: &'static str) -> bool {
        if self.stage != "downloading" {
            return false;
        }
        *self = Self::stage(stage, self.received);
        true
    }
}

// Check for cancellation on every read, but notify the webview only on the
// first and last chunks and at most four times per second in between.
#[derive(Default)]
struct DownloadMeter {
    last: Option<Duration>,
}

impl DownloadMeter {
    fn report(
        &mut self,
        progress: &watch::Sender<Progress>,
        elapsed: Duration,
        received: usize,
        size: usize,
    ) -> bool {
        let span = self.last.map(|last| elapsed - last);
        if received == 0
            || (received < size && span.is_some_and(|s| s < Duration::from_millis(250)))
        {
            return progress.borrow().stage == "downloading";
        }
        self.last = Some(elapsed);
        progress.send_if_modified(|p| {
            if p.stage != "downloading" {
                return false;
            }
            if let Some(span) = span.filter(|s| !s.is_zero()) {
                let rate = ((received - p.received) as f64 / span.as_secs_f64()) as u64;
                p.speed = if p.speed == 0 || span >= Duration::from_secs(1) {
                    rate
                } else {
                    (rate + p.speed) / 2
                };
            }
            p.received = received;
            true
        })
    }
}

enum Completion {
    Release(Info),
    Restarted,
}

pub struct Updater {
    dir: PathBuf,
    tasks: JoinSet<Result<Completion>>,
    progress: watch::Sender<Progress>,
    changes: watch::Receiver<Progress>,
    info: Option<Info>,
    error: Option<&'static str>,
}
impl Updater {
    pub fn new(dir: PathBuf) -> Self {
        let (progress, changes) = watch::channel(Progress::default());
        Self {
            progress,
            changes,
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
        if enabled && !self.info.as_ref().is_some_and(|i| i.status == "ready") {
            self.check();
        }
    }
    pub fn check(&mut self) {
        self.check_with(|| http::latest().map_err(request_error));
    }
    fn check_with(&mut self, fetch: impl FnOnce() -> Result<Vec<u8>> + Send + 'static) {
        if self.busy() || self.error == Some("updateRollback") {
            return;
        }
        self.error = None;
        // Keep verified staging available if a manual refresh cannot reach GitHub.
        self.info = self.info.take().filter(|info| info.status == "ready");
        self.progress.send_replace(Progress::stage("checking", 0));
        let dir = self.dir.clone();
        self.tasks.spawn_blocking(move || {
            let bytes = fetch()?;
            let mut info = compare(&bytes, env!("CARGO_PKG_VERSION"))?;
            if let Some(package) = &info.package
                && let Some(bytes) = package.cached(&dir)
            {
                // Older clients cached only the ZIP. Rebuild staging from verified bytes.
                install::unpack(&dir, package, &bytes)?;
                info.status = "ready";
            }
            Ok(Completion::Release(info))
        });
    }
    pub fn download(&mut self, requested: &str) -> Result<()> {
        self.download_with(requested, |package, progress| {
            http::package(&package.path, package.size, progress).map_err(request_error)
        })
    }
    fn download_with(
        &mut self,
        requested: &str,
        fetch: impl FnOnce(&Package, &mut dyn FnMut(usize) -> bool) -> Result<Vec<u8>> + Send + 'static,
    ) -> Result<()> {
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
        let progress = self.progress.clone();
        progress.send_replace(Progress::stage("downloading", 0));
        self.tasks.spawn_blocking(move || {
            let start = Instant::now();
            let mut meter = DownloadMeter::default();
            let bytes = fetch(&package, &mut |received| {
                meter.report(&progress, start.elapsed(), received, package.size)
            })?;
            // Transition under the same lock as cancellation. Once verification
            // starts, cancellation must never interrupt a file write or install.
            if !progress.send_if_modified(|p| p.leave_download("verifying")) {
                return Err(CANCELLED);
            }
            save_verified(&dir, &package, &bytes)?;
            progress.send_replace(Progress::stage("extracting", bytes.len()));
            install::unpack(&dir, &package, &bytes)?;
            Ok(Completion::Release(Info {
                latest,
                status: "ready",
                package: Some(package),
            }))
        });
        Ok(())
    }
    pub fn cancel_download(&mut self) {
        if self.busy() {
            self.progress
                .send_if_modified(|p| p.leave_download("cancelling"));
        }
    }
    pub fn restart(&mut self, requested: &str, reconnect: bool) -> Result<()> {
        if self.busy() || self.error == Some("updateRollback") {
            return Err(INVALID);
        }
        let info = self
            .info
            .as_ref()
            .filter(|i| i.status == "ready" && i.latest == requested)
            .ok_or(INVALID)?;
        let package = info.package.clone().ok_or(INVALID)?;
        let dir = self.dir.clone();
        self.error = None;
        self.progress
            .send_replace(Progress::stage("installing", package.size));
        self.tasks.spawn_blocking(move || {
            install::restart(&dir, &package, reconnect)?;
            Ok(Completion::Restarted)
        });
        Ok(())
    }
    pub fn installing(&self) -> bool {
        self.busy() && self.progress.borrow().stage == "installing"
    }
    // A watch channel coalesces intermediate reads if the UI is busy. No
    // download or archive I/O runs on the actor that services live tunnels.
    pub async fn advance(&mut self) -> bool {
        let result = tokio::select! {
            _ = self.changes.changed() => return false,
            result = self.tasks.join_next() => result,
        };
        match result {
            Some(Ok(Ok(Completion::Release(info)))) => self.info = Some(info),
            Some(Ok(Ok(Completion::Restarted))) => return true,
            // A timeout during the last blocking read is also an accepted cancellation.
            Some(Ok(Err(_))) if self.progress.borrow().stage == "cancelling" => (),
            Some(Ok(Err(error))) => {
                if self.progress.borrow().stage == "checking"
                    && !matches!(error, "updateNetwork" | "updateLimit")
                {
                    self.info = None;
                } else if matches!(error, "updateMismatch" | "updateArchive")
                    && let Some(info) = &mut self.info
                {
                    info.status = "available";
                }
                self.error = Some(error);
            }
            _ => self.error = Some("updateNetwork"),
        }
        false
    }
    pub fn open_folder(&self) -> Result<()> {
        if !self.info.as_ref().is_some_and(|i| i.status == "ready") || !self.dir.is_dir() {
            return Err(STORAGE);
        }
        let package = self
            .info
            .as_ref()
            .and_then(|i| i.package.as_ref())
            .ok_or(STORAGE)?;
        let folder = package.unpacked_dir(&self.dir);
        if !folder.is_dir() {
            return Err(STORAGE);
        }
        let path: Vec<_> = folder.as_os_str().encode_wide().chain([0]).collect();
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
        let progress = *self.progress.borrow();
        let status = match (self.busy(), info) {
            (true, _) => progress.stage,
            (false, Some(i)) => i.status,
            (false, None) if self.error.is_some() => "failed",
            _ => "idle",
        };
        let received = match status {
            "ready" => package.map_or(0, |p| p.size),
            "downloading" | "cancelling" | "verifying" | "extracting" | "installing" => {
                progress.received
            }
            _ => 0,
        };
        json!({
            "auto": auto, "status": status, "error": self.error,
            "latest": info.map(|i| &i.latest), "file": package.map(|p| &p.name),
            "size": package.map(|p| p.size), "received": received,
            "cancelled": status == "available" && progress.stage == "cancelling",
            "speed": if status == "downloading" { progress.speed } else { 0 },
        })
    }
}
