// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
use std::{env, fs, path::PathBuf, process::Command};

// Hosted MSVC runners can have the SDK installed without an initialized
// developer shell. The resource compiler lives under a versioned SDK bin.
fn sdk_resource_compiler() -> Option<PathBuf> {
    let bin = PathBuf::from(env::var_os("ProgramFiles(x86)")?).join("Windows Kits/10/bin");
    fs::read_dir(bin)
        .ok()?
        .flatten()
        .filter(|entry| entry.file_name().to_string_lossy().starts_with("10."))
        .map(|entry| entry.path().join("x64/rc.exe"))
        .filter(|path| path.is_file())
        .max()
}

fn main() {
    println!("cargo:rerun-if-changed=ui/frpc.ico");
    println!("cargo:rerun-if-changed=Cargo.toml");
    let out = PathBuf::from(env::var_os("OUT_DIR").unwrap());
    let res = out.join("desktop.res");
    let rc = find_msvc_tools::find_windows_sdk(&env::var("TARGET").unwrap())
        .and_then(|sdk| {
            sdk.path()
                .map(|dir| dir.join("rc.exe"))
                .find(|p| p.is_file())
        })
        .or_else(sdk_resource_compiler)
        .unwrap_or_else(|| "rc.exe".into());
    fs::write(
        out.join("desktop.rc"),
        format!(
            r#"
1 ICON "ui/frpc.ico"
1 VERSIONINFO
FILEVERSION {0},{1},{2},0
PRODUCTVERSION {0},{1},{2},0
FILEOS 0x40004
FILETYPE 1
BEGIN
    BLOCK "StringFileInfo"
    BEGIN
        BLOCK "040904B0"
        BEGIN
            VALUE "FileDescription", "frpc Desktop"
            VALUE "FileVersion", "{3}"
            VALUE "ProductName", "frpc Desktop"
            VALUE "ProductVersion", "{3}"
            VALUE "OriginalFilename", "frpc-desktop.exe"
        END
    END
    BLOCK "VarFileInfo"
    BEGIN
        VALUE "Translation", 0x409, 1200
    END
END
"#,
            env!("CARGO_PKG_VERSION_MAJOR"),
            env!("CARGO_PKG_VERSION_MINOR"),
            env!("CARGO_PKG_VERSION_PATCH"),
            env!("CARGO_PKG_VERSION")
        ),
    )
    .unwrap();
    let status = Command::new(rc)
        .args(["/nologo", "/fo"])
        .arg(&res)
        .arg(out.join("desktop.rc"))
        .status()
        .expect("Install the Windows SDK resource compiler");
    assert!(status.success(), "Windows resource compilation failed");
    println!("cargo:rustc-link-arg={}", res.display());
}
