## v0.73.0-ui.2 · 远程端口范围与自动分配

* frps 可设置 `allowPorts` 和 `autoAssignPortsOnly = true`，要求 TCP、UDP 代理仅使用服务端自动分配的端口。默认关闭，已有配置保持原行为。
* frpc 新建 TCP、UDP 代理时默认选择「自动分配」，frps 概览显示分配策略和允许端口。
* frps 概览新增「端口范围」编辑窗口。可直接保存到启动时指定的普通 TOML 文件，并对比当前生效与重启后生效的策略。未设面板密码或配置不支持写入时提供手动配置片段。
* 两端顶部导航新增自愿赞助入口，可查看和保存微信赞赏码或支付宝收款码。赞助对象为本改版维护者，所有功能仍免费使用。

### 升级说明

* 保留原有配置，替换程序后重启。运行 `frps --version` 或 `frpc --version` 应显示 `0.73.0-ui.2`。使用自定义 `webServer.assetsDir` 时不会加载新版内置面板。
* 在 **frps → 概览 → 端口范围**（刷新旁）输入例如 `20000-20099,21000`。直接保存需要设置面板密码、用 `-c` 指定非模板的普通 TOML 文件，并拥有文件及目录的写权限。保存后手动重启 frps 生效。
* 启用「仅自动分配」前，请把现有 TCP、UDP 代理的 `remotePort` 改为 `0` 或省略，避免重连时固定端口请求被拒绝。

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
