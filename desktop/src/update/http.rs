// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
//! Synchronous WinHTTP for the desktop updater. Run on a blocking worker.
use std::{
    ffi::c_void,
    ptr::{null, null_mut},
    time::{Duration, Instant},
};
use windows_sys::{Win32::Networking::WinHttp::*, w};

#[derive(Debug)]
pub(super) enum Error {
    Network,
    RateLimited,
    Invalid,
}

enum Host {
    Api,
    GitHub,
    Assets,
}

pub(super) fn latest() -> Result<Vec<u8>, Error> {
    get(
        Host::Api,
        "/repos/Yangshengyi035717/frp/releases/latest",
        1024 * 1024,
        &mut |_| {},
    )
}

pub(super) fn package(
    path: &str,
    size: usize,
    mut progress: impl FnMut(usize),
) -> Result<Vec<u8>, Error> {
    let (version, file) = path
        .strip_prefix("/Yangshengyi035717/frp/releases/download/v")
        .and_then(|s| s.split_once('/'))
        .ok_or(Error::Invalid)?;
    if size == 0
        || version.is_empty()
        || !version
            .bytes()
            .all(|b| b.is_ascii_alphanumeric() || b".-".contains(&b))
        || file != format!("frpc-desktop_{version}_windows_amd64.zip")
    {
        return Err(Error::Invalid);
    }
    let bytes = get(Host::GitHub, path, size, &mut progress)?;
    if bytes.len() != size {
        return Err(Error::Invalid);
    }
    Ok(bytes)
}

// Only the object path and signed query are taken from the redirect. WinHTTP
// connects to the literal asset host, never a server parsed out of Location.
fn asset_path(location: &str) -> Result<&str, Error> {
    location
        .strip_prefix("https://release-assets.githubusercontent.com")
        .filter(|s| {
            s.starts_with('/')
                && !s.starts_with("//")
                && s.bytes()
                    .all(|b| b.is_ascii_graphic() && !matches!(b, b'\\' | b'#'))
        })
        .ok_or(Error::Invalid)
}

fn get(
    host: Host,
    path: &str,
    limit: usize,
    progress: &mut dyn FnMut(usize),
) -> Result<Vec<u8>, Error> {
    let server = match host {
        Host::Api => w!("api.github.com"),
        Host::GitHub => w!("github.com"),
        Host::Assets => w!("release-assets.githubusercontent.com"),
    };
    let accept = match host {
        Host::Api => w!("application/vnd.github+json"),
        _ => w!("application/octet-stream"),
    };
    let types = [accept, null()];
    let path: Vec<_> = path.encode_utf16().chain([0]).collect();
    let session;
    let connection;
    let request;
    // SAFETY: UTF-16 strings and the accept list are null terminated. All calls
    // are synchronous; handles drop in request, connection, session order.
    unsafe {
        session = Handle::new(WinHttpOpen(
            w!("frpc-desktop"),
            WINHTTP_ACCESS_TYPE_AUTOMATIC_PROXY,
            null(),
            null(),
            0,
        ))?;
        if WinHttpSetTimeouts(session.0, 10_000, 10_000, 15_000, 30_000) == 0 {
            return Err(Error::Network);
        }
        connection = Handle::new(WinHttpConnect(
            session.0,
            server,
            INTERNET_DEFAULT_HTTPS_PORT,
            0,
        ))?;
        request = Handle::new(WinHttpOpenRequest(
            connection.0,
            w!("GET"),
            path.as_ptr(),
            null(),
            null(),
            types.as_ptr(),
            WINHTTP_FLAG_SECURE | WINHTTP_FLAG_ESCAPE_DISABLE_QUERY,
        ))?;
        let disabled =
            WINHTTP_DISABLE_COOKIES | WINHTTP_DISABLE_AUTHENTICATION | WINHTTP_DISABLE_REDIRECTS;
        if WinHttpSetOption(
            request.0,
            WINHTTP_OPTION_DISABLE_FEATURE,
            (&raw const disabled).cast(),
            size_of_val(&disabled) as u32,
        ) == 0
            || WinHttpSendRequest(request.0, null(), 0, null(), 0, 0, 0) == 0
            || WinHttpReceiveResponse(request.0, null_mut()) == 0
        {
            return Err(Error::Network);
        }
    }
    match request.header(WINHTTP_QUERY_STATUS_CODE)?.as_str() {
        "200" => request.body(limit, progress),
        "301" | "302" | "303" | "307" | "308" if matches!(host, Host::GitHub) => {
            let location = request.header(WINHTTP_QUERY_LOCATION)?;
            get(Host::Assets, asset_path(&location)?, limit, progress)
        }
        "403" if matches!(host, Host::Api) => Err(Error::RateLimited),
        "429" => Err(Error::RateLimited),
        status if status.starts_with('3') => Err(Error::Invalid),
        _ => Err(Error::Network),
    }
}

struct Handle(*mut c_void);

impl Drop for Handle {
    fn drop(&mut self) {
        // SAFETY: each handle is non-null and owned by a single wrapper.
        unsafe { WinHttpCloseHandle(self.0) };
    }
}

impl Handle {
    fn new(raw: *mut c_void) -> Result<Self, Error> {
        if raw.is_null() {
            return Err(Error::Network);
        }
        Ok(Self(raw))
    }

    fn header(&self, query: u32) -> Result<String, Error> {
        let mut buf = [0u16; 8192];
        let mut len = size_of_val(&buf) as u32;
        // SAFETY: WinHTTP takes and returns byte counts, excluding the final
        // UTF-16 null character from the successful result length.
        let ok = unsafe {
            WinHttpQueryHeaders(
                self.0,
                query,
                null(),
                buf.as_mut_ptr().cast(),
                &mut len,
                null_mut(),
            )
        };
        if ok == 0 {
            return Err(Error::Invalid);
        }
        String::from_utf16(&buf[..len as usize / 2]).map_err(|_| Error::Invalid)
    }

    fn body(&self, limit: usize, progress: &mut dyn FnMut(usize)) -> Result<Vec<u8>, Error> {
        let start = Instant::now();
        let mut last_report = start;
        let mut reported = 0;
        let mut data = Vec::new();
        let mut buf = [0u8; 32 * 1024];
        loop {
            if start.elapsed() > Duration::from_secs(180) {
                return Err(Error::Network);
            }
            // Probe one extra byte for oversized responses, even without Content-Length.
            let remaining = limit - data.len();
            let len = buf.len().min(remaining.saturating_add(1));
            let mut read = 0;
            // SAFETY: the synchronous read cannot write beyond the supplied buffer.
            let ok =
                unsafe { WinHttpReadData(self.0, buf.as_mut_ptr().cast(), len as u32, &mut read) };
            if ok == 0 {
                return Err(Error::Network);
            }
            if read == 0 {
                return Ok(data);
            }
            if read as usize > remaining {
                return Err(Error::Invalid);
            }
            data.extend_from_slice(&buf[..read as usize]);
            // Report bytes actually delivered, including slow or chunked transfers.
            if data.len() == limit
                || data.len() - reported >= buf.len()
                || last_report.elapsed() >= Duration::from_millis(100)
            {
                reported = data.len();
                progress(reported);
                last_report = Instant::now();
            }
        }
    }
}
