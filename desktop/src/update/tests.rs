// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
use super::*;

fn release(v: &str) -> Value {
    let name = format!("frpc-desktop_{v}_windows_amd64.zip");
    json!({
        "tag_name": format!("v{v}"), "draft": false, "prerelease": false,
        "assets": [{
            "name": name, "size": 3, "state": "uploaded",
            "digest": format!("sha256:{:x}", Sha256::digest(b"zip")),
            "browser_download_url":format!("https://github.com/Yangshengyi035717/frp/releases/download/v{v}/{name}"),
        }],
    })
}
fn parse(data: &Value) -> Result<Info> {
    compare(&serde_json::to_vec(data).unwrap(), "0.73.0-ui.9")
}

#[test]
fn orders_core_and_ui_numerically() {
    for (v, status) in [
        ("0.73.0-ui.10", "available"),
        ("0.73.0-ui.9", "current"),
        ("0.73.0-ui.8", "ahead"),
        ("0.72.99-ui.1000", "ahead"),
        ("0.74.0-ui.1", "available"),
        ("1.0.0-ui.0", "available"),
    ] {
        let info = parse(&release(v)).unwrap();
        assert_eq!(info.status, status);
        assert_eq!(info.package.is_some(), status == "available");
    }
}
#[test]
fn ignores_test_releases_and_unexpected_versions() {
    for text in [
        "1.0.0",
        "0.73.0-ui.09",
        "1.0-ui.1",
        "1.0.0-ui.1-beta",
        "1.0.0-ui.1/other",
        "1.0.0-ui.4294967296",
    ] {
        assert!(parse(&release(text)).is_err());
    }
    for flag in ["draft", "prerelease"] {
        let mut r = release("0.73.0-ui.10");
        r[flag] = json!(true);
        assert!(parse(&r).is_err());
    }
}
#[test]
fn requires_the_exact_published_windows_desktop_package() {
    let mut r = release("0.73.0-ui.10");
    for (k, value) in [
        ("name", json!("frp_0.73.0-ui.10_windows_amd64.zip")),
        ("state", json!("new")),
        ("size", json!(MAX_SIZE + 1)),
        ("size", json!(0)),
        ("digest", Value::Null),
        ("digest", json!("sha256:abcd")),
        (
            "browser_download_url",
            json!("https://example.org/test.zip"),
        ),
    ] {
        let mut edited = r.clone();
        edited["assets"][0][k] = value;
        assert!(parse(&edited).is_err());
    }
    let duplicate = r["assets"][0].clone();
    r["assets"].as_array_mut().unwrap().push(duplicate);
    assert!(parse(&r).is_err());
}
#[test]
fn hash_failure_cannot_replace_an_existing_download() {
    let package = parse(&release("0.73.0-ui.10")).unwrap().package.unwrap();
    let dir = std::env::temp_dir().join(format!("frpc-update-test-{}", std::process::id()));
    fs::create_dir(&dir).unwrap();
    assert!(package.cached(&dir).is_none());
    save_verified(&dir, &package, b"zip").unwrap();
    assert!(package.cached(&dir).is_some());
    assert_eq!(save_verified(&dir, &package, b"bad"), Err("updateMismatch"));
    assert_eq!(fs::read(dir.join(&package.name)).unwrap(), b"zip");
    fs::write(dir.join(&package.name), b"bad").unwrap();
    assert!(package.cached(&dir).is_none());
    fs::remove_file(dir.join(&package.name)).unwrap();
    fs::remove_dir(dir).unwrap();
}
#[tokio::test]
async fn disabling_auto_check_does_not_start_a_job_or_allow_unsolicited_downloads() {
    let mut updater = Updater::new(PathBuf::new());
    updater.auto_check(false);
    assert!(!updater.busy());
    assert!(updater.download("0.73.0-ui.10").is_err());
    updater.info = Some(parse(&release("0.73.0-ui.10")).unwrap());
    assert!(updater.download("0.73.0-ui.11").is_err());
}
#[test]
#[ignore = "downloads a public desktop release from GitHub"]
fn live_github_release() {
    // Allow a saved release response when the unauthenticated API is rate limited.
    // The ZIP is always fetched by the normal WinHTTP download path.
    let release = match std::env::var_os("FRPC_TEST_RELEASE_JSON") {
        Some(path) => fs::read(path).unwrap(),
        None => http::latest().unwrap(),
    };
    let info = compare(&release, "0.0.0-ui.0").unwrap();
    let p = info.package.unwrap();
    let mut received = 0;
    let mut reports = 0;
    let bytes = http::package(&p.path, p.size, |n| {
        if n == 0 {
            return true;
        }
        assert!(n > received && n <= p.size);
        reports += 1;
        received = n;
        true
    })
    .unwrap();
    assert!(reports > 1);
    assert_eq!(received, p.size);
    assert_eq!(format!("{:x}", Sha256::digest(&bytes)), p.sha256);
    assert!(bytes.starts_with(b"PK"));
    let dir = std::env::temp_dir().join(format!("frpc-live-{}", nonce().unwrap()));
    save_verified(&dir, &p, &bytes).unwrap();
    install::unpack(&dir, &p, &bytes).unwrap();
    let staged = p.unpacked_dir(&dir);
    assert_eq!(fs::read_dir(&staged).unwrap().count(), 1);
    assert_eq!(
        fs::read(staged.join("frpc-desktop.exe")).unwrap(),
        install::executable(&p, &p.cached(&dir).unwrap()).unwrap(),
    );
    fs::remove_dir_all(dir).unwrap();
    println!(
        "verified {} ({} bytes, {reports} progress reports)",
        p.name, p.size
    );
}

#[test]
fn progress_is_throttled_and_tracks_recent_speed() {
    let (progress, mut changes) = watch::channel(Progress::stage("downloading", 0));
    let mut meter = DownloadMeter::default();
    let mut report = |ms, bytes| meter.report(&progress, Duration::from_millis(ms), bytes, 1500);
    assert!(report(0, 0));
    assert!(!changes.has_changed().unwrap());
    assert!(report(1000, 100));
    assert_eq!(changes.borrow_and_update().received, 100);
    for n in 1..250 {
        assert!(report(1000 + n, 100 + n as usize));
    }
    assert!(!changes.has_changed().unwrap());
    assert!(report(1250, 350));
    assert_eq!(changes.borrow_and_update().speed, 1000);
    assert!(report(1500, 1100));
    assert_eq!(changes.borrow_and_update().speed, 2000);
    assert!(report(3500, 1300));
    assert_eq!(changes.borrow_and_update().speed, 100);
    assert!(report(3501, 1500));
    assert_eq!(changes.borrow().received, 1500);
}

#[tokio::test]
async fn cancellation_before_or_after_last_read_preserves_cache_and_allows_retry() {
    let dir = std::env::temp_dir().join(format!("frpc-cancel-test-{}", nonce().unwrap()));
    let mut u = Updater::new(dir.clone());
    let v = "0.73.0-ui.10";
    let old = parse(&release(v)).unwrap().package.unwrap();
    save_verified(&dir, &old, b"zip").unwrap();
    let mut updated = release(v);
    updated["assets"][0]["digest"] = json!(format!("sha256:{:x}", Sha256::digest(b"new")));
    u.info = Some(parse(&updated).unwrap());
    for eof in [false, true] {
        let (started, wait) = tokio::sync::oneshot::channel();
        let (resume, paused) = tokio::sync::oneshot::channel();
        u.download_with(v, move |_, report| {
            assert!(report(if eof { 3 } else { 1 }));
            started.send(()).unwrap();
            paused.blocking_recv().unwrap();
            if !eof {
                assert!(!report(2));
                return Err(CANCELLED);
            }
            Ok(b"new".to_vec())
        })
        .unwrap();
        wait.await.unwrap();
        u.cancel_download();
        u.cancel_download();
        assert_eq!(u.snapshot(false)["status"], "cancelling");
        assert!(u.restart(v, false).is_err());
        resume.send(()).unwrap();
        while u.busy() {
            assert!(!u.advance().await);
        }
        let retry = u.snapshot(false);
        assert_eq!(retry["status"], "available");
        assert_eq!(retry["cancelled"], true);
        assert_eq!(retry["received"], 0);
        assert!(retry["error"].is_null());
        assert_eq!(old.cached(&dir).unwrap(), b"zip");
    }
    u.download_with(v, |_, _| Ok(b"bad".to_vec())).unwrap();
    while u.busy() {
        assert!(!u.advance().await);
    }
    assert_eq!(u.snapshot(false)["error"], "updateMismatch");
    assert_eq!(u.snapshot(false)["cancelled"], false);
    assert_eq!(old.cached(&dir).unwrap(), b"zip");
    fs::remove_dir_all(dir).unwrap();
}

#[tokio::test]
async fn refresh_keeps_ready_on_transient_errors_only() {
    let mut u = Updater::new(PathBuf::new());
    let mut info = parse(&release("0.73.0-ui.10")).unwrap();
    info.status = "ready";
    u.info = Some(info);
    for e in ["updateNetwork", "updateLimit", INVALID] {
        u.check_with(move || Err(e));
        u.cancel_download();
        assert_eq!(u.snapshot(false)["status"], "checking");
        while u.busy() {
            assert!(!u.advance().await);
        }
        let refreshed = u.snapshot(false);
        assert_eq!(refreshed["error"], e);
        if e == INVALID {
            assert_eq!(refreshed["status"], "failed");
            assert!(refreshed["file"].is_null());
        } else {
            assert_eq!(refreshed["status"], "ready");
            assert_eq!(refreshed["latest"], "0.73.0-ui.10");
            assert_eq!(refreshed["received"], 3);
        }
    }
}

#[tokio::test]
async fn progress_is_observable_before_completion_and_resets_on_failure() {
    let mut u = Updater::new(PathBuf::new());
    u.info = Some(parse(&release("0.73.0-ui.10")).unwrap());
    let (tx, rx) = tokio::sync::oneshot::channel::<()>();
    u.tasks.spawn(async move {
        let _ = rx.await;
        Err("updateNetwork")
    });
    u.progress.send_replace(Progress {
        stage: "downloading",
        received: 2,
        speed: 25,
    });
    assert!(!u.advance().await);
    let data = u.snapshot(true);
    assert_eq!(data["received"], 2);
    assert_eq!(data["size"], 3);
    assert_eq!(data["speed"], 25);
    assert_eq!(data["status"], "downloading");
    assert!(u.restart("0.73.0-ui.10", true).is_err());
    for phase in ["verifying", "extracting"] {
        u.progress.send_replace(Progress::stage(phase, 3));
        u.cancel_download();
        assert!(!u.advance().await);
        assert_eq!(u.snapshot(true)["status"], phase);
    }
    tx.send(()).unwrap();
    assert!(!u.advance().await);
    let retry = u.snapshot(false);
    assert_eq!(retry["received"], 0);
    assert_eq!(retry["status"], "available");
    assert_eq!(retry["error"], "updateNetwork");
    assert!(u.restart("0.73.0-ui.10", false).is_err());
}

#[tokio::test]
async fn restart_requires_ready_matching_version_and_rechecks_cached_zip() {
    let dir = std::env::temp_dir().join(format!("frpc-ready-test-{}", nonce().unwrap()));
    let mut u = Updater::new(dir);
    let mut info = parse(&release("0.73.0-ui.10")).unwrap();
    info.status = "ready";
    u.info = Some(info);
    u.auto_check(true);
    assert!(!u.busy());
    assert!(u.restart("0.73.0-ui.11", false).is_err());
    assert!(!u.busy());
    u.restart("0.73.0-ui.10", false).unwrap();
    u.cancel_download();
    assert!(u.installing());
    while u.busy() {
        assert!(!u.advance().await);
    }
    assert_eq!(u.snapshot(true)["error"], "updateMismatch");
    assert_eq!(u.snapshot(true)["status"], "available");
}
