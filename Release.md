## v0.73.0-ui.1 · Web 控制台更新

基于上游 frp 0.73.0 的独立界面版本。

* 重新设计 frpc、frps 的内置登录页和管理面板；支持简体中文、English、日本語、明暗主题和手机布局。
* 支持密码显隐、登录错误提示、退出登录以及登录后返回原页面。浏览器会话最长 12 小时，保留 CLI 和 SDK 的 Basic Auth。
* 继续使用各端原有的 TOML 配置。网页登录使用各自的 `webServer.user` 和 `webServer.password`；远程访问请启用 HTTPS。自定义 `webServer.assetsDir` 仍使用原认证机制。

### 上游版本说明 / Upstream release notes

## Improvements

* Upgraded golib to v0.8.4 for pooled buffers in `Join`, zero-allocation stream encryption, and reuse of pre-derived keys across connections.
* Upgraded yamux to v0.4.0 with pooled segmented receive buffers and dynamic stream receive windows (512 KiB to 6 MiB) to reduce memory usage and improve keepalive stability under high load.

## Fixes

* Fixed frps sending duplicate work connection requests on pool misses during bursts, which could overflow the pool and log `work connection pool is full, discarding` errors.
* Fixed HTTP gzip compression (`static_file` plugin and dashboard static assets) mishandling error, empty, `HEAD`, `Range` (`206`), pre-compressed, and hijacked responses by deferring compression until the first non-empty write and honoring `Accept-Encoding` and `Vary`.
* Fixed frpc QUIC connection failures caused by dual-stack UDP sockets.
* Fixed read timeouts breaking HTTP keep-alive and WebSocket connections when compression or encryption is enabled.
* For `tcpmux` (`httpconnect`) with authentication enabled and `passthrough=false`, frps now checks `Proxy-Authorization` before sending `200 OK` and returns `407 Proxy Authentication Required` for unauthenticated requests.
