// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
#![windows_subsystem = "windows"]
mod app;
mod config;
#[cfg(test)]
mod integration;
mod relay;
mod session;
mod transport;
mod update;
mod wire;
use app::{App, Command};
use base64::{Engine, engine::general_purpose::STANDARD};
use config::Store;
use serde_json::{Value, json};
use std::{env, path::PathBuf};
use tao::{
    dpi::LogicalSize,
    event::{Event, WindowEvent},
    event_loop::{ControlFlow, EventLoopBuilder},
    platform::windows::IconExtWindows,
    window::{Icon, Theme, WindowBuilder},
};
use tokio::{runtime::Builder, sync::mpsc};
use windows_sys::Win32::UI::WindowsAndMessaging::{MB_ICONERROR, MB_OK, MessageBoxW};
use wry::{NewWindowResponse, WebContext, WebViewBuilder, WebViewBuilderExtWindows};

fn main() {
    if let Err(message) = launch() {
        let message: Vec<_> = message.encode_utf16().chain([0]).collect();
        // SAFETY: both UTF-16 strings remain valid through the modal call.
        unsafe {
            MessageBoxW(
                std::ptr::null_mut(),
                message.as_ptr(),
                windows_sys::w!("frpc Desktop"),
                MB_ICONERROR | MB_OK,
            );
        }
    }
}

fn theme(dark: bool) -> Theme {
    if dark { Theme::Dark } else { Theme::Light }
}

fn launch() -> Result<(), &'static str> {
    let dir = PathBuf::from(env::var_os("LOCALAPPDATA").ok_or("LOCALAPPDATA is unavailable.")?)
        .join("frpc-desktop");
    // A newly launched version must wait for the previous process to release
    // the per-profile lock. A normal second launch still fails immediately.
    let arg = env::args_os().nth(1);
    let resume_after_update = match arg.as_ref().and_then(|arg| arg.to_str()) {
        Some(update::RESUME) => Some(true),
        Some(update::UPDATED) => Some(false),
        _ => None,
    };
    let started = std::time::Instant::now();
    let opened = loop {
        match Store::open(&dir) {
            Err(e)
                if resume_after_update.is_some()
                    && e.raw_os_error() == Some(32)
                    && started.elapsed().as_secs() < 15 =>
            {
                std::thread::sleep(std::time::Duration::from_millis(100));
            }
            result => break result,
        }
    };
    let (store, config) = opened.map_err(|err| match err.raw_os_error() {
        Some(32) => "客户端已在运行。frpc Desktop is already running.",
        _ => r"无法打开本地配置，未覆盖原文件。Check access to %LOCALAPPDATA%\frpc-desktop and your Windows account.",
    })?;
    let events = EventLoopBuilder::<Value>::with_user_event().build();
    let size = events
        .primary_monitor()
        .map(|m| {
            let screen = m.size().to_logical::<f64>(m.scale_factor());
            LogicalSize::new(
                1360.0_f64.min(screen.width * 0.93),
                860.0_f64.min(screen.height * 0.85),
            )
        })
        .unwrap_or(LogicalSize::new(1200., 760.));
    let window = WindowBuilder::new()
        .with_title("frpc Desktop")
        .with_inner_size(size)
        .with_min_inner_size(LogicalSize::new(760., 500.))
        .with_window_icon(Icon::from_resource(1, None).ok())
        .with_theme(Some(theme(config.dark)))
        .with_visible(false)
        .build(&events)
        .map_err(|_| "无法创建窗口。Could not open the desktop window.")?;

    let runtime = Builder::new_multi_thread()
        .worker_threads(2)
        .enable_all()
        .build()
        .map_err(|_| "无法启动网络服务。Could not start the network runtime.")?;
    let (commands, rx) = mpsc::channel(64);
    let emitter = events.create_proxy();
    let resume = config.connect_on_launch(resume_after_update);
    runtime.spawn(
        App::new(store, config, resume, move |event| {
            let _ = emitter.send_event(event);
        })
        .run(rx),
    );

    // Bundle the whole frontend in the executable. No local HTTP listener or
    // remote assets. All mutations go through the same typed IPC boundary.
    let html = include_str!("../ui/index.html")
        .replace("/*STYLE*/", include_str!("../ui/style.css"))
        .replace(
            "@summit",
            &STANDARD.encode(include_bytes!("../ui/summit.webp")),
        )
        .replace("/*LOCALE*/", include_str!("../ui/locale.js"))
        .replace("/*CLIENT*/", include_str!("../ui/client.js"))
        .replace(
            "@wechat",
            &STANDARD.encode(include_bytes!("../../web/shared/sponsor/wechat.png")),
        )
        .replace(
            "@alipay",
            &STANDARD.encode(include_bytes!("../../web/shared/sponsor/alipay.png")),
        );
    let errors = events.create_proxy();
    // WebView2 reports NavigateToString as a data: navigation but commits it
    // as about:blank. Only permit our initial in-memory document, once.
    let first = std::cell::Cell::new(true);
    let mut context = WebContext::new(Some(dir.join("webview")));
    let view = WebViewBuilder::new_with_web_context(&mut context)
        .with_incognito(true)
        .with_devtools(false)
        .with_browser_accelerator_keys(false)
        .with_default_context_menus(false)
        .with_navigation_handler(move |uri| {
            first.replace(false) && (uri.starts_with("data:text/html") || uri == "about:blank")
        })
        .with_new_window_req_handler(|_, _| NewWindowResponse::Deny)
        .with_ipc_handler(move |request| {
            let body = request.body();
            if body.len() <= 16_384
                && let Ok(cmd) = serde_json::from_str::<Command>(body)
                && commands.try_send(cmd).is_ok()
            {
                return;
            }
            let _ = errors.send_event(json!({"event":"error", "reason":"invalid"}));
        })
        .with_html(html)
        .build(&window)
        .map_err(|_| "无法打开界面。请安装或修复 Microsoft Edge WebView2 Runtime。")?;
    window.set_visible(true);
    let mut installing = false;
    events.run(move |event, _, flow| {
        *flow = ControlFlow::Wait;
        match event {
            Event::UserEvent(data) => {
                if data["event"] == "relaunch" {
                    *flow = ControlFlow::Exit;
                    return;
                }
                if let Some(status) = data["update"]["status"].as_str() {
                    installing = status == "installing";
                }
                if let Some(dark) = data["dark"].as_bool() {
                    window.set_theme(Some(theme(dark)));
                }
                let _ = view.evaluate_script(&format!("window.receive({data})"));
            }
            Event::WindowEvent {
                event: WindowEvent::CloseRequested,
                ..
            } if !installing => *flow = ControlFlow::Exit,
            _ => {}
        }
    })
}
