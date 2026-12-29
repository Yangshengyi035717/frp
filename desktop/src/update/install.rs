// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
//! Only the verified Windows desktop executable is ever extracted. Installation
//! happens next to the running image so that a rename stays on the same volume.
use super::{MAX_SIZE, Package, Result, nonce, write_atomic};
use std::{
    env, fs,
    io::{self, Cursor, Read, Write},
    path::Path,
    process::Command,
};
use zip::ZipArchive;

const EXE: &str = "frpc-desktop.exe";
const ARCHIVE: &str = "updateArchive";
const INSTALL: &str = "updateInstall";
pub(crate) const UPDATED: &str = "--after-update";
pub(crate) const RESUME: &str = "--resume-after-update";

pub(super) fn executable(package: &Package, zip: &[u8]) -> Result<Vec<u8>> {
    let mut archive = ZipArchive::new(Cursor::new(zip)).map_err(|_| ARCHIVE)?;
    if !(1..=4).contains(&archive.len()) {
        return Err(ARCHIVE);
    }
    let prefix = format!("{}/", package.name.strip_suffix(".zip").ok_or(ARCHIVE)?);
    let mut image = None;
    for i in 0..archive.len() {
        let file = archive.by_index(i).map_err(|_| ARCHIVE)?;
        let name = file
            .name_raw()
            .strip_prefix(prefix.as_bytes())
            .ok_or(ARCHIVE)?;
        if file.is_symlink() || file.encrypted() || file.size() > MAX_SIZE as u64 {
            return Err(ARCHIVE);
        }
        if name.is_empty() && file.is_dir() {
            continue;
        }
        if !file.is_file() {
            return Err(ARCHIVE);
        }
        if matches!(name, b"LICENSE" | b"README.md") {
            continue;
        }
        if name != EXE.as_bytes() || image.is_some() {
            return Err(ARCHIVE);
        }
        let expected = file.size() as usize;
        let mut bytes = Vec::new();
        file.take(MAX_SIZE as u64 + 1)
            .read_to_end(&mut bytes)
            .map_err(|_| ARCHIVE)?;
        if bytes.len() != expected || !windows_x64(&bytes) {
            return Err(ARCHIVE);
        }
        image = Some(bytes);
    }
    image.ok_or(ARCHIVE)
}

fn windows_x64(bytes: &[u8]) -> bool {
    if bytes.len() < 64 || !bytes.starts_with(b"MZ") {
        return false;
    }
    let pe = u32::from_le_bytes(bytes[60..64].try_into().unwrap()) as usize;
    // Check the PE signature, AMD64 machine, executable (not DLL) flags and PE32+.
    let Some(header) = bytes.get(pe..).and_then(|tail| tail.get(..26)) else {
        return false;
    };
    pe >= 64
        && header.starts_with(b"PE\0\0\x64\x86")
        && u16::from_le_bytes([header[22], header[23]]) & 0x2002 == 0x0002
        && header[24..] == [0x0b, 0x02]
}

pub(super) fn unpack(dir: &Path, package: &Package, zip: &[u8]) -> Result<()> {
    let bytes = executable(package, zip)?;
    // No archive entry is used as a filesystem path.
    write_atomic(&package.unpacked_dir(dir), EXE, &bytes)
}

fn verified_image(dir: &Path, package: &Package) -> Result<Vec<u8>> {
    let zip = package.cached(dir).ok_or("updateMismatch")?;
    let image = executable(package, &zip)?;
    let staged = fs::File::open(package.unpacked_dir(dir).join(EXE)).map_err(|_| ARCHIVE)?;
    let mut bytes = Vec::new();
    staged
        .take(image.len() as u64 + 1)
        .read_to_end(&mut bytes)
        .map_err(|_| ARCHIVE)?;
    if image != bytes {
        return Err(ARCHIVE);
    }
    Ok(image)
}

pub(super) fn restart(dir: &Path, package: &Package, reconnect: bool) -> Result<()> {
    let current = env::current_exe().map_err(|_| INSTALL)?;
    let image = verified_image(dir, package)?;
    replace_and_launch(&current, &image, |app| {
        Command::new(app)
            .arg(if reconnect { RESUME } else { UPDATED })
            .spawn()
            .map(|_| ())
    })
}

// Windows allows a running image to be renamed, but not overwritten in place.
// Keep the previous image as a backup. Never quit on a failed install or spawn.
fn replace_and_launch(
    current: &Path,
    image: &[u8],
    launch: impl FnOnce(&Path) -> io::Result<()>,
) -> Result<()> {
    let parent = current.parent().ok_or(INSTALL)?;
    let id = nonce()?;
    let pending = parent.join(format!(".frpc-{id}.new"));
    let backup = parent.join(format!(
        "frpc-desktop-{}-{id}.bak",
        env!("CARGO_PKG_VERSION")
    ));
    let mut file = fs::File::create_new(&pending).map_err(|_| INSTALL)?;
    let saved = file.write_all(image).and_then(|_| file.sync_all());
    drop(file);
    if saved.and_then(|_| fs::rename(current, &backup)).is_err() {
        let _ = fs::remove_file(&pending);
        return Err(INSTALL);
    }
    if fs::rename(&pending, current)
        .and_then(|_| launch(current))
        .is_err()
    {
        fs::rename(&backup, current).map_err(|_| "updateRollback")?;
        let _ = fs::remove_file(&pending);
        return Err(INSTALL);
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::update::save_verified;
    use sha2::{Digest, Sha256};
    use zip::{ZipWriter, write::SimpleFileOptions};

    fn zip_with(name: &str, exe: &[u8]) -> (Package, Vec<u8>) {
        let mut w = ZipWriter::new(Cursor::new(Vec::new()));
        let root = "frpc-desktop_1.0.0-ui.1_windows_amd64";
        let options =
            SimpleFileOptions::default().compression_method(zip::CompressionMethod::Deflated);
        w.start_file(format!("{root}/LICENSE"), options).unwrap();
        w.write_all(b"test").unwrap();
        w.start_file(format!("{root}/{name}"), options).unwrap();
        w.write_all(exe).unwrap();
        let data = w.finish().unwrap().into_inner();
        (
            Package {
                name: format!("{root}.zip"),
                path: String::new(),
                size: data.len(),
                sha256: format!("{:x}", Sha256::digest(&data)),
            },
            data,
        )
    }
    fn fixture() -> Vec<u8> {
        let mut exe = vec![0; 256];
        exe[..2].copy_from_slice(b"MZ");
        exe[60] = 128;
        exe[128..134].copy_from_slice(b"PE\0\0\x64\x86");
        exe[150] = 0x02;
        exe[152..154].copy_from_slice(&[0x0b, 0x02]);
        exe
    }
    fn test_path() -> std::path::PathBuf {
        let dir = env::temp_dir().join(format!("frpc-refresh-{}", nonce().unwrap()));
        fs::create_dir(&dir).unwrap();
        dir
    }
    #[test]
    fn rejects_other_paths_and_incompatible_images() {
        for name in [
            "../frpc-desktop.exe",
            "other/frpc-desktop.exe",
            "frps.exe",
            "frpc-desktop.exe.cmd",
        ] {
            let (p, data) = zip_with(name, &fixture());
            assert_eq!(executable(&p, &data), Err(ARCHIVE));
        }
        let (p, data) = zip_with(EXE, b"not an image");
        assert_eq!(executable(&p, &data), Err(ARCHIVE));
        assert_eq!(executable(&p, b"not a zip"), Err(ARCHIVE));
        for (offset, value) in [(132, 0x4c), (150, 0), (151, 0x20), (153, 1)] {
            let mut exe = fixture();
            exe[offset] = value;
            assert!(!windows_x64(&exe));
        }
    }
    #[test]
    fn extracts_only_the_desktop_file_and_detects_later_changes() {
        let dir = test_path();
        let (p, zip) = zip_with(EXE, &fixture());
        save_verified(&dir, &p, &zip).unwrap();
        unpack(&dir, &p, &zip).unwrap();
        let extracted = p.unpacked_dir(&dir);
        assert_eq!(fs::read_dir(&extracted).unwrap().count(), 1);
        assert_eq!(verified_image(&dir, &p).unwrap(), fixture());
        fs::write(extracted.join(EXE), b"changed").unwrap();
        assert_eq!(verified_image(&dir, &p), Err(ARCHIVE));
        fs::write(dir.join(&p.name), b"changed").unwrap();
        assert_eq!(verified_image(&dir, &p), Err("updateMismatch"));
        fs::remove_dir_all(dir).unwrap();
    }
    #[test]
    fn restores_old_app_on_launch_failure() {
        let dir = test_path();
        let app = dir.join(EXE);
        fs::write(&app, b"original").unwrap();
        let result = replace_and_launch(&app, b"candidate", |path| {
            assert_eq!(fs::read(path)?, b"candidate");
            Err(io::ErrorKind::PermissionDenied.into())
        });
        assert_eq!(result, Err(INSTALL));
        assert_eq!(fs::read(&app).unwrap(), b"original");
        assert_eq!(fs::read_dir(&dir).unwrap().count(), 1);
        fs::remove_dir_all(dir).unwrap();
    }
    #[test]
    fn windows_running_image_can_be_replaced_and_relaunched() {
        // Run only a private copy of this test binary, never a user installation.
        let me = env::current_exe().unwrap();
        if let Some(marker) = env::var_os("FRPC_TEST_UPDATE_COPY") {
            assert_eq!(me.file_name().unwrap(), EXE);
            assert_eq!(me.parent().unwrap().file_name().unwrap(), marker);
            assert!(me.parent().unwrap().starts_with(env::temp_dir()));
            let bytes = fs::read(&me).unwrap();
            replace_and_launch(&me, &bytes, |path| {
                let output = Command::new(path).arg("--list").output()?;
                assert!(output.status.success());
                assert!(String::from_utf8_lossy(&output.stdout).contains("windows_running_image"));
                Ok(())
            })
            .unwrap();
            return;
        }
        let dir = test_path();
        let app = dir.join(EXE);
        fs::copy(me, &app).unwrap();
        let result = Command::new(app)
            .args([
                "--exact",
                "update::install::tests::windows_running_image_can_be_replaced_and_relaunched",
            ])
            .env("FRPC_TEST_UPDATE_COPY", dir.file_name().unwrap())
            .output()
            .unwrap();
        assert!(
            result.status.success(),
            "{} {}",
            String::from_utf8_lossy(&result.stdout),
            String::from_utf8_lossy(&result.stderr)
        );
        assert_eq!(fs::read_dir(&dir).unwrap().count(), 2);
        fs::remove_dir_all(dir).unwrap();
    }
}
