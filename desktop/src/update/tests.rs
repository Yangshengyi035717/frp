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
    assert!(!package.cached(&dir));
    save_verified(&dir, &package, b"zip").unwrap();
    assert!(package.cached(&dir));
    assert_eq!(save_verified(&dir, &package, b"bad"), Err("updateMismatch"));
    assert_eq!(fs::read(dir.join(&package.name)).unwrap(), b"zip");
    fs::write(dir.join(&package.name), b"bad").unwrap();
    assert!(!package.cached(&dir));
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
#[ignore = "downloads the latest public release from GitHub"]
fn live_github_release() {
    let release = http::latest().unwrap();
    let info = compare(&release, "0.0.0-ui.0").unwrap();
    let p = info.package.unwrap();
    let bytes = http::package(&p.path, p.size).unwrap();
    assert_eq!(format!("{:x}", Sha256::digest(&bytes)), p.sha256);
    assert!(bytes.starts_with(b"PK"));
    println!("verified {} ({} bytes)", p.name, p.size);
}
