## v0.73.0-ui.16 · 中英文 README 首页改版

* [中文首页](https://github.com/Yangshengyi035717/frp/blob/v0.73.0-ui.16/README_zh.md)和[英文首页](https://github.com/Yangshengyi035717/frp/blob/v0.73.0-ui.16/README.md)新增项目简介、技术徽章和快捷导航，登录页预览下方可直接选择 Windows 或 Linux 下载包。
* 本次只更新文档和版本标识，未改动程序功能、协议或配置。已使用 ui.15 的用户无需为此重启服务。

## v0.73.0-ui.15 · 下载取消、进度估算与日志重连

* **下载更新**：frps、frpc 面板和 Windows 桌面端显示下载速度和预计剩余时间，支持取消后重新下载。桌面端会等当前网络请求结束再停止。
* **已下载的更新**：重新检查时遇到断网或 GitHub 限流，保留已校验的更新。Go 面板在程序重启后也能通过版本检查找回同目录的匹配包；重启更新前仍需联网核对正式版。
* **多标签页**：修复 GitHub 响应慢时其他标签页读不到更新状态的问题。过期的取消请求不会中断新任务。
* **实时日志**：Go 面板在请求超时后从上次读取位置自动重试；历史记录重置时会提醒部分日志可能缺失。
* **升级**：已启用 `webServer.allowUpdate = true` 的 ui.14 面板可直接选择「重启并更新」。此开关默认关闭。升级到 ui.15 后才可取消后续下载。[操作与恢复说明](https://github.com/Yangshengyi035717/frp/blob/v0.73.0-ui.15/README_zh.md#go-版面板检查更新)。

## v0.73.0-ui.14 · frps / frpc 主机下载与重启更新

* **首次升级**：ui.13 及更早的 Go 面板仍使用原流程。请先备份配置和程序，使用旧面板的「升级程序」后手动重启一次，或下载本页对应平台的包，核对 SHA-256 后替换程序并重启。
* **下载到服务器 / 客户端**：内置面板将更新包保存到运行当前程序的主机，与可执行文件同目录。显示真实字节进度和校验后的完整路径，关闭浏览器不影响下载，不会自动中断隧道。
* **重启并更新**：二次确认后重新核对正式版及本地包，检查新程序版本和配置，保留同目录旧版备份，只替换当前程序。Linux 保留 PID，Windows 等待旧进程释放端口。重启会短暂断线，请重新登录检查版本。
* **启用方式**：内置面板需设置强密码，远程访问请使用 HTTPS。将 `webServer.allowUpdate = true` 写入对应 TOML 顶层并重启；默认只检查版本。详见[操作与恢复说明](https://github.com/Yangshengyi035717/frp/blob/v0.73.0-ui.14/README_zh.md#go-版面板检查更新)。

## v0.73.0-ui.13 · 三端隧道筛选、单条重试与桌面自动连接

* **frpc Desktop**：在「概览」点击「异常」，可查看所有注册失败、地址已变化的隧道；支持按状态、协议、ID、名称和地址组合筛选。排除冲突后只需重试失败的隧道，不必断开其他连接。地址变化时仍需人工核对。
* **连接体验**：首次核对证书后，可在桌面端「服务器设置」开启「打开客户端时自动连接」。默认关闭，不修改 Windows 启动项。网络中断后显示重试倒计时，可立即重试或取消。
* **frpc Web**：「代理 → 存储」增加启用状态和地址、域名筛选。状态页与存储页各自保留筛选条件，从详情返回时不丢失。
* **frps Web**：「隧道管理」支持按 ID、端口、域名、路径、服务名搜索，叠加协议和运行状态，显示匹配数并可一键重置。
* **升级**：ui.12 桌面端可在「检查更新」中下载并重启；更早版本需手动解压替换一次。三端可按需分别升级，现有隧道协议和凭据不变。[界面预览与说明](https://github.com/Yangshengyi035717/frp/blob/v0.73.0-ui.13/README_zh.md#界面预览)。

## v0.73.0-ui.12 · 桌面端下载进度、自动解压与一键重启更新

* **旧版用户**：ui.11 及更早版本需先[下载 Windows x64 桌面包](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.12/frpc-desktop_0.73.0-ui.12_windows_amd64.zip)，退出后手动解压、替换一次 `frpc-desktop.exe`。原有配置不变，无需升级 frps。
* **下载进度**：从 ui.12 开始，更新窗口显示实际下载百分比、已接收大小、总大小和速度。选择「后台继续」后，主窗口仍会显示进度。
* **自动解压**：下载后核对 SHA-256，校验通过才提取桌面程序。下载和解压期间隧道保持运行。
* **重启由你决定**：「稍后再说」保留当前运行状态；「立即重启更新」重新核对文件、备份旧程序并启动新版。原先在线的客户端会尝试重连。程序目录需可写，详见[更新和恢复说明](https://github.com/Yangshengyi035717/frp/blob/v0.73.0-ui.12/desktop/README.md#检查更新)。

## v0.73.0-ui.11 · 统一隧道管理与远程访问地址

* **升级前请注意**：已启用隧道认证的服务端，升级后八种协议在新建和重连时都必须提供凭据。请为原先未绑定的 HTTP 等代理规划迁移，备份配置及同目录的 `.tunnels.json`。旧 TCP/UDP 绑定保持有效。
* **frps**：按端口、域名及路径、私有服务名签发隧道，支持编辑绑定、协议开关、停用和撤销。仅 TCP/UDP 使用端口池。共享入口需先在 frps.toml 中启用。
* **Go 版 frpc**：输入 ID 和 Key 即可识别八种协议。保存后在列表和详情中查看、复制访问地址。私有隧道不提供公网地址，访问端使用单独的密钥。
* **Windows Rust 桌面版**：支持 TCP、UDP、HTTP、HTTPS、TCPMux、STCP、SUDP 的识别和转发，保留原有配置，支持复制完整地址。XTCP 和访问端请使用 Go 版。
* [配置、迁移和界面预览](https://github.com/Yangshengyi035717/frp/blob/v0.73.0-ui.11/README_zh.md#隧道凭据与一对一端口绑定)。请升级相应的服务端和客户端后再使用新协议。

## v0.73.0-ui.10 · frpc 与 frps 内置面板检查更新和升级程序

* **旧版 Go 用户请先手动升级**：下载 [Windows x64 双端 ZIP](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.10/frp_0.73.0-ui.10_windows_amd64.zip)、[Linux x64 客户端 frpc](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.10/frpc_0.73.0-ui.10_linux_amd64.tar.gz) 或 [Linux x64 服务端 frps](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.10/frps_0.73.0-ui.10_linux_amd64.tar.gz)，对照 [SHA256SUMS.txt](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.10/SHA256SUMS.txt) 校验，备份程序和配置后替换对应程序并重启。Rust 桌面端的更新方式不变。
* **检查更新**：设置强密码 `webServer.password` 并登录内置面板，远程访问请使用 HTTPS。默认在进入面板时和页面保持打开期间每 12 小时检查本仓库的 GitHub 最新正式版。点击右上角「检查更新」（刷新图标）可手动检查或关闭自动检查，开关保存在当前浏览器中。
* **下载**：程序按 GitHub 提供的 SHA-256 校验对应平台的压缩包，再交给浏览器保存。下载不会替换程序。
* **升级程序（默认关闭）**：在对应的 `frpc.toml` 或 `frps.toml` 顶层设置 `webServer.allowUpdate = true` 并重启该程序。发现新版后，点击「升级程序」并再次确认，只替换提供当前面板的程序，在同目录保留 `<文件名>.<旧版本>.bak`。**不会自动重启，手动重启后新版本才生效。**

## v0.73.0-ui.9 · 桌面客户端自动检查更新

* 旧版用户请先[下载 frpc Desktop v0.73.0-ui.9（Windows x64）](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.9/frpc-desktop_0.73.0-ui.9_windows_amd64.zip)，退出桌面端后解压替换 `frpc-desktop.exe`。无需升级 frps 或修改隧道配置。
* 桌面端默认在启动时和此后每 12 小时后台检查一次更新，发现新版只提示，不影响隧道。点击右上角「检查更新」（刷新图标）可手动检查或关闭自动检查，未登录也能使用。
* 只检查 `Yangshengyi035717/frp` 的 GitHub Releases 最新正式版，按 `vX.Y.Z-ui.N` 的四段数字比较版本，只匹配对应的 Windows x64 桌面 ZIP，不上传业务配置。
* 点击「下载新版」后，客户端按 GitHub 提供的 SHA-256 校验 ZIP 并保存到 `%LOCALAPPDATA%/frpc-desktop/updates`。点击「打开文件夹」，退出桌面端，解压替换 EXE 后重新打开。客户端不会自动安装或重启。

## v0.73.0-ui.8 · 桌面客户端新增赞助入口

* 在 **frpc Desktop** 顶部工具栏点击「赞助」，即可查看或保存与 Web 面板相同的微信赞赏码和支付宝收款码。两张 PNG 原图均内嵌在程序中，离线或未配置服务器时也可使用。
* 赞助界面支持简体中文、English、日本語及明暗主题。赞助完全自愿，所有功能仍免费使用。客户端不处理付款，扫码后请核对收款方。
* 只需更新桌面客户端，无需升级 frps 或修改隧道配置。

## v0.73.0-ui.7 · Rust 独立 Windows 桌面客户端

这是首个包含桌面端下载包的版本。ui.6 构建未发布；ui.7 已补充 Windows SDK 资源编译器的查找路径。

* 新增 **frpc Desktop**。下载 `frpc-desktop_0.73.0-ui.7_windows_amd64.zip`，解压并运行 `frpc-desktop.exe`。适用于 Windows 10/11 x64，需要 Microsoft Edge WebView2 Runtime；不需要 frpc.exe、TOML 或本地面板端口。
* 在本改版 frps 的「隧道管理」先签发 TCP / UDP 隧道，再用服务器连接地址、bindPort 和 auth.token 登录。核对 TLS 指纹后，用隧道 ID 和 Key 获取绑定端口。桌面版只转发到本机回环地址，不接受自选远程端口。
* 新增中、英、日三语与明暗主题、实时流量、延迟、启停、编辑、断线重连和可筛选的运行日志。配置使用当前 Windows 用户的 DPAPI 加密保存。证书变更时会暂停连接，需重新核对指纹。
* 已使用本改版 ui.5 的 frps 可直接连接，无需为了桌面版更换服务端。其他协议、非回环目标或手写配置请继续使用原 Go 客户端。保留 Windows Go 双端包及 Linux 服务端包，三个压缩包均可用 SHA256SUMS.txt 校验。

## v0.73.0-ui.5 · 隧道端口筛选与运行状态修复

* 创建隧道时，frps 会在实际代理监听地址上检查 TCP 和 UDP 是否都能绑定。自动分配跳过已绑定、已占用、服务保留及无法监听的端口；手动指定不可用端口时不签发凭据，可直接换号或留空重试。
* 修复客户端正常连接后，隧道管理把自身监听误报为占用的问题。刷新列表可区分「隧道运行中」「等待客户端连接」「端口冲突」，并单独标明超出当前允许范围的隧道。
* 仅需更新并重启 frps，保留原配置及相邻的隧道绑定文件。无需重建隧道、修改 ID、Key 或升级现有 ui.4 客户端。签发时的检查不长期占用系统端口，若其他程序随后抢占端口，注册时仍会检查，不会擅自换号。

## v0.73.0-ui.4 · 双通道日志与实时查看

* 两端支持在文件日志配置下开启 `log.console = true`。文件继续按天轮转，并按 `log.maxDays` 清理过期归档；仅控制台输出颜色。设为 `log.to = "console"` 时不会重复打印。旧配置不变。
* 在 frpc 和 frps 的 **日志** 页查看本次启动以来最近 1,000 条记录。支持上滚暂停、恢复跟随、按关键字与级别筛选、下载当前结果。面板使用独立内存缓存，不读取磁盘上的日志或归档。超过 4 KiB 的单条日志仅在面板中省略。
* 使用内置面板并设置 `webServer.password` 后才能查看日志。`frpc --config-dir` 多实例模式下不展示共享进程日志。请保护下载的日志，分享前检查是否包含敏感信息。
* 升级时先替换程序，再调整各自的 TOML 并重启。日志设置不随代理热重载生效；使用旧程序时请先移除其不支持的 `log.console` 字段。

## v0.73.0-ui.3 · 隧道凭据与端口策略热更新

### 隧道凭据与一对一端口绑定

* **frps → 概览 → 隧道管理** 可按 TCP 或 UDP 创建隧道。每条隧道有唯一的隧道 ID、Key 和远程端口；端口从当前允许的端口池中选择，留空端口时由服务端自动挑选。同一端口不能分配给其他隧道，UDP 与 TCP 也不能共用同一个数字端口。
* 创建成功后仅显示一次隧道 Key，列表和详情接口不再返回 Key。服务端只在 `<frps.toml>.tunnels.json` 中保存 ID、协议、端口和 Key 的 SHA-256 哈希，不保存明文 Key。请立即保存凭据；遗失后只能撤销并重新创建。
* 首次创建隧道后，服务端要求所有新建或重连的 TCP、UDP 代理提交与该代理协议一致、端口匹配的隧道 ID 和 Key，不允许携带固定 `remotePort` 或 `loadBalancer.group`。撤销隧道只阻止后续注册，不中断已有连接；即使撤销最后一条隧道并重启，认证要求仍然生效，不会退回匿名模式。
* 在 `frpc.toml` 顶层设置 `store.path = "./frpc_store.json"` 并重启客户端（已启用存储的保留原路径）。进入 **frpc → 代理 → 存储 → 新建代理**，选择与隧道一致的协议，填写 ID 和 Key 后点击「获取端口」。远程端口只读，不再接受任意 `1-65535` 端口。客户端使用 `remotePort = 0`，创建时复核绑定，注册时由 frps 再次校验并分配端口。
* 代理详情和存储列表不回显 Key。编辑时需重新输入 Key；通过 API 启停已有代理时，只有协议和隧道 ID 不变才可沿用原 Key。原始配置编辑器仍可查看手写的 TOML，请保护客户端配置和存储文件。

### 端口策略热更新

* 在 **frps → 概览 → 端口范围** 点击「保存并应用」，`allowPorts` 和 `autoAssignPortsOnly` 成功写入 TOML 后立即生效，无需重启。新注册和重新注册的 TCP、UDP 代理遵循新规则，已运行的代理保留原端口和连接。
* 手动修改 TOML 不会触发自动更新。在线编辑可用时，重新打开「端口范围」即可查看并应用有效的非空端口列表和分配模式；只读模式仍需手动修改文件并重启 `frps`。

### 升级说明

* 保留原有 TOML 配置，替换程序后重启。运行 `frps --version` 或 `frpc --version` 应显示 `0.73.0-ui.3`。使用自定义 `webServer.assetsDir` 时不会加载新版内置面板。
* 创建或撤销隧道需使用内置面板、设置 `webServer.password`、通过 `-c` 指定配置文件，并允许 `frps` 在配置目录创建和替换文件。在线保存端口策略还需要可写且不含模板的普通 TOML 文件。
* `frps` 与 `frpc` 应同时升级到本版本，才能使用隧道查询和凭据认证。连接旧版 frps 时无法获取隧道端口；一旦服务端创建过隧道，旧版 frpc 和未填写凭据的 TCP/UDP 代理将无法注册。HTTP、HTTPS、TCPMux、STCP、SUDP、XTCP 等其他代理类型不受隧道凭据约束。
* **迁移时同时备份、移动配置和绑定文件**（例如 `frps.toml` 和 `frps.toml.tunnels.json`），并限制访问权限。绑定文件损坏或不可读时 frps 拒绝启动；文件缺失时，下次启动会按未启用隧道认证处理。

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
