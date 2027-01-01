<p align="center">
  <img src="web/frps/src/assets/icons/logo.svg" width="80" height="80" alt="frp">
</p>

<h1 align="center">frp</h1>

<p align="center">
  <strong>用一台公网服务器，远程访问内网里的 NAS、电脑和开发站点。</strong>
</p>

<p align="center">
  在 frps 控制台分配端口或绑定域名，再用 frpc 连接本地服务。<br>
  在浏览器里查看流量和日志，或用 Windows 桌面端管理隧道，无需手写 TOML。<br>
  <sub>基于 <a href="https://github.com/fatedier/frp">fatedier/frp</a> 的独立改版 · 中英日三语 · 明暗双主题</sub>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache_2.0-007ec6?style=flat-square" alt="License: Apache 2.0"></a>
  <a href="https://github.com/Yangshengyi035717/frp/releases/latest"><img src="https://img.shields.io/badge/Release-v0.73.0--ui.16-2563eb?style=flat-square&amp;logo=github&amp;logoColor=white" alt="Release: v0.73.0-ui.16"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26-008da8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.26"></a>
  <a href="web/frps/package.json"><img src="https://img.shields.io/badge/Web-Vue_3_%2B_TypeScript-218467?style=flat-square&amp;logo=vuedotjs&amp;logoColor=white" alt="Web: Vue 3 + TypeScript"></a>
  <a href="desktop/README.md"><img src="https://img.shields.io/badge/Desktop-Rust_%C2%B7_Windows_x64-3659b6?style=flat-square&amp;logo=rust&amp;logoColor=white" alt="Desktop: Rust · Windows x64"></a>
</p>

<p align="center">
  <a href="#下载与安装">下载</a> ·
  <a href="#界面预览">界面预览</a> ·
  <a href="#隧道凭据与一对一端口绑定">隧道管理</a> ·
  <a href="#go-版面板检查更新">面板更新</a> ·
  <a href="Release.md">更新日志</a> ·
  <a href="#赞助本改版">赞助支持</a> ·
  <a href="README.md">English</a>
</p>

[![frps 登录页：语言选择、主题切换和登录表单](doc/pic/ui/login.jpg)](doc/pic/ui/login.jpg)

## 下载与安装

**Windows 免配置文件版**：[下载 frpc Desktop v0.73.0-ui.16（x64）](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.16/frpc-desktop_0.73.0-ui.16_windows_amd64.zip) · [连接说明与排查](desktop/README.md)。独立 Rust 客户端，无需另装 Go 版 frpc。

**Go 版 v0.73.0-ui.16（x64）**：[Windows 双端 ZIP](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.16/frp_0.73.0-ui.16_windows_amd64.zip) · [Linux 客户端 frpc](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.16/frpc_0.73.0-ui.16_linux_amd64.tar.gz) · [Linux 服务端 frps](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.16/frps_0.73.0-ui.16_linux_amd64.tar.gz) · [SHA-256 校验清单](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.16/SHA256SUMS.txt) · [面板检查更新](#go-版面板检查更新)

## 界面预览

以下截图使用示例数据，点击图片可查看原图。客户端和服务端都支持明暗主题。

### frpc Desktop · Windows 独立版

解压后双击 `frpc-desktop.exe`。在本改版 frps（ui.5 或 ui.7 至 ui.16）先创建隧道，再填写服务器地址、`bindPort` 和 `auth.token`，核对 TLS 证书指纹后连接。默认使用 Windows 当前账户加密保存配置，支持三种语言与明暗主题。

[![Rust 桌面客户端：连接状态、延迟、实时流量与隧道启停](doc/pic/ui/frpc-desktop-overview.png)](doc/pic/ui/frpc-desktop-overview.png)

<details>
<summary>查看首次连接、新建隧道、检查更新和赞助界面</summary>

[![首次连接：服务器地址、连接端口和令牌](doc/pic/ui/frpc-desktop-connect.png)](doc/pic/ui/frpc-desktop-connect.png)

粘贴服务端签发的 ID 和 Key，点击「识别隧道」。协议和远程访问地址由服务端确定，只需填写本地服务。

[![新建隧道：识别 HTTPS 域名](doc/pic/ui/frpc-desktop-tunnel.png)](doc/pic/ui/frpc-desktop-tunnel.png)

**定位异常**：点击概览中的「异常」可查看全部注册失败或地址已变化的隧道。按状态、协议和隧道 ID、名称或地址组合筛选。排除冲突后，点击「重试」仅重新注册这一条，不打断其他隧道。地址变化时请先核对绑定。

[![桌面端隧道状态筛选与单条重试](doc/pic/ui/frpc-desktop-filters.png)](doc/pic/ui/frpc-desktop-filters.png)

**自动连接**：首次核对服务器证书后，可在右上角「服务器设置」开启「打开客户端时自动连接」。默认关闭，不会设置 Windows 开机自启。断网后概览显示重试倒计时，也可立即重试或取消。

[![桌面端断线重试倒计时](doc/pic/ui/frpc-desktop-retry.png)](doc/pic/ui/frpc-desktop-retry.png)

桌面端默认在启动时和此后每 12 小时后台检查本仓库的 GitHub 最新正式版，不影响隧道。点击右上角「检查更新」（刷新图标）可手动检查或关闭自动检查，未登录也能使用。

**从 ui.11 或更早版本升级**：请先退出旧版，手动解压一次，用上方桌面包里的 `frpc-desktop.exe` 替换旧程序。保留原有配置，无需升级 frps。

**从 ui.12 开始**，点击「下载新版」后，可以查看下载百分比、已下载大小、总大小和速度。点击「后台继续」可收起弹窗。下载完成后，客户端核对 GitHub 提供的 SHA-256，校验通过才会自动解压。

**从 ui.15 开始**，下载时还会显示预计剩余时间。可点击「取消下载」，等当前网络请求结束后重新下载。校验、解压和安装期间不能取消。更新就绪后，若再次检查遇到断网或 GitHub 限流，仍可安装已校验的版本。下方更新截图以 ui.15 → ui.16 为例，实际版本以 Releases 为准。

[![桌面版下载进度（示例数据）](doc/pic/ui/frpc-desktop-update-progress.png)](doc/pic/ui/frpc-desktop-update-progress.png)

点击「立即重启更新」才会替换程序并重新打开。重启会短暂中断隧道，原先在线的客户端会尝试重连。点击「稍后再说」不影响当前转发，可从右上角再次打开更新窗口。程序目录需要写入权限，旧版保留为 `.bak`。[手动更新和恢复](desktop/README.md#检查更新)。

[![桌面版解压完成与重启提示（示例数据）](doc/pic/ui/frpc-desktop-update.png)](doc/pic/ui/frpc-desktop-update.png)

点击顶部工具栏的「赞助」，可离线查看或保存微信赞赏码和支付宝收款码原图，无需配置服务器。赞助完全自愿，桌面客户端不处理付款。

[![桌面版赞助：微信赞赏码与支付宝收款码](doc/pic/ui/frpc-desktop-sponsor.png)](doc/pic/ui/frpc-desktop-sponsor.png)

</details>

桌面版需要 Windows 10/11 x64 和 WebView2 Runtime。支持 TCP、UDP、HTTP、HTTPS、TCPMux、STCP、SUDP 转发到本机回环地址。要使用 XTCP、访问端或现有 TOML，请选择 Go 版 `frpc.exe`。

### frpc 客户端（Go 版 Web 控制台）

在代理列表中按运行状态筛选隧道，查看每个代理的远程地址、本地地址和配置来源。

[![frpc 深色主题：代理状态、远程地址与本地地址](doc/pic/ui/frpc.jpg)](doc/pic/ui/frpc.jpg)

在 **新建代理** 中填写隧道 ID 和 Key，点击「识别隧道」。选择本地服务，保存后在列表和详情中查看或复制远程访问地址。

[![frpc 自动识别协议和远程访问地址](doc/pic/ui/frpc-tunnel-proxy.jpg)](doc/pic/ui/frpc-tunnel-proxy.jpg)

[![各协议的访问地址、运行状态和本地服务](doc/pic/ui/frpc-addresses.jpg)](doc/pic/ui/frpc-addresses.jpg)

**代理 → 存储**：按已启用或已禁用、类型、名称、地址和域名筛选。「已启用」是配置状态，不代表代理正在运行。状态页和存储页分别保留筛选条件，从详情返回后仍有效，刷新浏览器页面后清空。

[![frpc 存储代理组合筛选](doc/pic/ui/frpc-filters.png)](doc/pic/ui/frpc-filters.png)

<details>
<summary>查看 frpc 主机下载进度（示例数据）</summary>

[![frpc 面板检查更新（示例数据）](doc/pic/ui/frpc-update.png)](doc/pic/ui/frpc-update.png)

</details>

### frps 服务端

在概览中查看在线客户端、活跃代理、当前连接数，以及当天的入站和出站流量。

[![frps 浅色主题：服务端概览、网络流量与代理类型分布](doc/pic/ui/frps.jpg)](doc/pic/ui/frps.jpg)

在 **隧道管理** 中统一签发、编辑、停用或撤销八种协议的绑定。注册 Key 仅显示一次。

[![frps 隧道管理：端口范围、隧道列表与撤销操作](doc/pic/ui/frps-tunnels.jpg)](doc/pic/ui/frps-tunnels.jpg)

按隧道 ID、端口、域名、路径或服务名搜索，再叠加协议和状态。列表显示匹配数与总数。端口策略变更后，正在运行的隧道也可能标为超出范围。

[![frps 在 12 条记录中筛选出 4 条运行中的 HTTP 隧道](doc/pic/ui/frps-filters.png)](doc/pic/ui/frps-filters.png)

<details>
<summary>查看 frps 下载进度、保存位置与重启确认（ui.15 → ui.16 示例）</summary>

[![frps 下载速度、预计剩余时间与取消下载](doc/pic/ui/frps-update-progress.png)](doc/pic/ui/frps-update-progress.png)

[![frps 保存位置与重启入口（示例数据）](doc/pic/ui/frps-update.png)](doc/pic/ui/frps-update.png)

[![frps 确认重启与备份提示（示例数据）](doc/pic/ui/frps-update-confirm.png)](doc/pic/ui/frps-update-confirm.png)

</details>

> **ui.11 升级提示**：如果已启用隧道认证，升级服务端后，原先不需要凭据的 HTTP 等非端口代理在下次注册时也需要凭据。请提前安排迁移，详见[隧道管理](#隧道凭据与一对一端口绑定)。

### 打开管理面板

登录时请使用对应端配置中的 `webServer.user` 和 `webServer.password`，而不是客户端连接服务端时使用的 `auth.token`。远程访问请启用 HTTPS。

在 `frpc.toml` 或 `frps.toml` 顶层设置以下字段（已有配置请直接修改，勿重复添加）。把密码占位符换成自己的密码，两端可以分别设置。

```toml
webServer.addr = "127.0.0.1"
webServer.port = 7400  # 客户端示例；服务端可用 7001
webServer.user = "admin"
webServer.password = "<请替换为面板密码>"
```

重启相应程序后，在运行该程序的机器上打开 `http://127.0.0.1:7400`（服务端示例为 `http://127.0.0.1:7001`）。登录页和管理面板均可切换语言和明暗主题。客户端面板还可查看服务端实际分配的远程端口。

### Go 版面板检查更新

**从 ui.14 开始，更新包保存在运行面板的主机上，不再交给浏览器下载。** 例如，frps 运行在 `/opt/frp/frps`，更新包就保存在 `/opt/frp/`，不受启动目录和配置文件位置影响。frpc 面板只更新对应的 Go 客户端。

**首次升级**：ui.13 及更早版本没有「重启并更新」。请先备份配置和程序，使用旧面板的「升级程序」（如已启用）后手动重启一次，或从 [Releases](https://github.com/Yangshengyi035717/frp/releases/latest) 下载对应的 Windows / Linux x64 包，校验、替换程序并重启。

1. **启用**：为内置面板设置强密码 `webServer.password`，远程访问使用 HTTPS。将 `webServer.allowUpdate = true` 写在 `frps.toml` 或 `frpc.toml` 顶层并重启对应程序。默认关闭时只检查版本。多实例 `frpc --config_dir` 不允许由单个面板更新整个进程。
2. **下载**：登录后点击右上角「检查更新」→「下载到服务器」或「下载到客户端」。关闭弹窗或浏览器不影响下载与隧道。校验大小和 SHA-256 后显示完整保存路径，不覆盖冲突文件。
3. **重启并更新**：在维护窗口点击并再次确认。程序重新核对 GitHub 正式版、磁盘上的包、新程序版本及当前配置，只解压替换本程序，旧版保存为 `<文件名>.<旧版本>.bak`。Linux 原进程重新执行，保留 PID，适用于 systemd；Windows 新进程等待旧进程释放端口。重启会短暂中断隧道并使当前面板会话失效，重新登录后核实运行版本。

**ui.15 起**，下载时可查看速度和预计剩余时间，点击「取消下载」后可重新下载。旧标签页的取消请求不会误停新任务。即使程序重启，下次成功检查版本时也会识别并校验同目录的更新包，匹配则无需再下载。更新就绪后，临时断网或 GitHub 限流不会清除保存路径；「重启并更新」仍需联网核对正式版。

自动检查仅在进入面板和页面打开期间每 12 小时执行一次，不自动下载、替换或重启；可按浏览器关闭。主机需能通过 HTTPS 访问 `api.github.com`、`release-assets.githubusercontent.com`，保留发布包中的程序名，且运行账户能在程序目录写入文件和创建硬链接。请勿将该目录作为公开静态目录。如果有同名冲突包或备份，请先核实并另存。若新版已启动但无法正常提供服务，停止程序后将备份恢复为原文件名再启动，配置和隧道存储无需覆盖。

### Windows 客户端快速配置（Go 版）

把以下内容保存为与 `frpc.exe` 同目录的 `frpc.toml`（不是 `.tom`），替换占位符。连接端口对应 `frps.toml` 的 `bindPort`，不是服务端面板端口。

```toml
serverAddr = "<服务端域名或 IP>"
serverPort = 7000
auth.method = "token"
auth.token = "<与 frps 相同的连接令牌>"
webServer.addr = "127.0.0.1"
webServer.port = 7400
webServer.user = "admin"
webServer.password = "<单独设置的客户端面板密码>"
store.path = "./frpc_store.json"
```

在该目录打开 PowerShell，执行 `.\frpc.exe verify -c .\frpc.toml`，校验通过后执行 `.\frpc.exe -c .\frpc.toml`。已有配置只需补齐缺少的顶层字段，保留原有存储路径。启用存储后，重启客户端，在 **代理 → 存储** 中即可看到「新建代理」。

### 同时输出到控制台和文件

从 `v0.73.0-ui.4` 起，`frpc.toml` 和 `frps.toml` 均支持下列顶层设置。已有 `log.to` 时修改原行，不要添加重复键。相对路径以**启动进程所在的工作目录**为准。

```toml
log.to = "./frpc.log"  # 服务端可改为 "./frps.log"
log.console = true
log.level = "info"
log.maxDays = 3
log.disablePrintColor = false
```

修改后重启对应程序。`log.console` 默认关闭；若 `log.to = "console"`，则只输出到控制台且不重复。文件按天轮转，轮转时按 `log.maxDays` 清理过期归档。需要脚本捕获纯文本时可设 `log.disablePrintColor = true`。

在内置管理面板中设置好 `webServer.password` 并登录，打开 **日志**，可查看本次启动以来最近 1,000 条记录。上滚或点击「暂停」冻结画面，「继续」追赶新日志；输入关键词、选择级别后可下载当前筛选结果。

从 ui.15 开始，日志请求超过 15 秒未完成时，面板会自动重试，从上次读到的位置继续。如果暂停过久或服务重启导致历史记录重置，面板会提示「部分日志可能缺失」。

面板不读取磁盘日志，超过 4 KiB 的单条记录仅在面板中省略。多配置 `frpc --config_dir` 不开放共享进程日志。分享日志前请检查并移除敏感信息。

## 为什么使用 frp？

通过在具有公网 IP 的节点上部署 frp 服务端，可以轻松地将内网服务穿透到公网，同时提供诸多专业的功能特性，这包括：

* 客户端服务端通信支持 TCP、QUIC、KCP 以及 Websocket 等多种协议。
* 采用 TCP 连接流式复用，在单个连接间承载更多请求，节省连接建立时间，降低请求延迟。
* 代理组间的负载均衡。
* 端口复用，多个服务通过同一个服务端端口暴露。
* 支持 P2P 通信，流量不经过服务器中转，充分利用带宽资源。
* 多个原生支持的客户端插件（静态文件查看，HTTPS/HTTP 协议转换，HTTP、SOCK5 代理等），便于独立使用 frp 客户端完成某些工作。
* 高度扩展性的服务端插件系统，易于结合自身需求进行功能扩展。
* 服务端和客户端 UI 页面。

## 文档

本改版的更新记录见[版本说明](Release.md)。通用配置和使用示例请参考 [frp 官方文档](https://gofrp.org)，核心功能的开发计划见[上游项目](https://github.com/fatedier/frp)。

### 仅从指定范围自动分配远程端口

进入 **frps → 概览 → 端口范围**（刷新按钮旁），填写 `20000-20099,21000`，打开「仅自动分配」。

点击「保存并应用」。`frps` 将 `allowPorts` 和 `autoAssignPortsOnly` 成功写入文件后，新规则立即适用于新注册和重新注册的 TCP、UDP 代理，无需重启。已运行的代理保留原端口，不会断开连接。

直接保存需要使用内置面板、设置 `webServer.password`，并通过 `-c` 指定可写且不含模板的普通 TOML 文件。服务进程还需要在配置目录中创建和替换文件的权限。

`frps` 不会自动监听文件变化。手动修改后，重新打开「端口范围」，确认端口列表有效且非空，再点击「保存并应用」即可应用这两项设置。若面板为只读模式，请参考生成的 TOML 片段修改配置文件并重启 `frps`。

也可以在 `frps.toml` 顶层手动配置端口池（放在任何表头之前）。端口范围包含两端，可组合多个范围或单个端口。

```toml
allowPorts = [{ start = 20000, end = 20099 }, { single = 21000 }]
autoAssignPortsOnly = true
```

客户端的 TCP 和 UDP 代理将 `remotePort` 设为 `0` 或直接省略。以下片段添加到 `frpc.toml`：

```toml
[[proxies]]
name = "local-web"
type = "tcp"
localIP = "127.0.0.1"
localPort = 8080
remotePort = 0
```

代理注册成功后，通过管理面板或 `frpc status -c frpc.toml` 查看实际分配的端口。
开启此模式必须提供合法的非空端口池。即使在池内，客户端也不能指定固定端口；无法分配时代理启动失败，不会改用范围外的端口。
默认不开启此模式。仅在服务端尚未签发过隧道时，旧版客户端或手写配置仍可在 `allowPorts` 内指定固定端口。该设置不改变控制端口、管理端口或 HTTP/HTTPS 监听端口。

### 隧道凭据与一对一端口绑定

在 **frps → 概览 → 隧道管理** 选择协议。每组 ID 和 Key 对应一项绑定，只有 TCP 和 UDP 占用独立端口。

| 协议 | 服务端绑定 | 客户端显示及使用方式 |
| --- | --- | --- |
| TCP / UDP | 从 `allowPorts` 内选择，留空自动筛选 | `主机:端口`，IPv6 自动加方括号 |
| HTTP | `vhostHTTPPort`、域名和路径前缀（默认 `/`） | 如 `http://docs.example.com:8080/guide` |
| HTTPS | `vhostHTTPSPort` 和域名 | HTTPS 网址；本地服务提供 TLS 证书 |
| TCPMux | `tcpmuxHTTPConnectPort` 和目标域名 | HTTP CONNECT 入口和目标域名，不是网页链接 |
| STCP / SUDP / XTCP | 唯一的私有服务名 | 没有公网地址。使用 Go 版访问端，填写 `serverName` 和单独的访问端密钥 `secretKey` |

域名解析、证书和防火墙放行需另行配置。监听端口设为 0 时面板提示对应的配置项；修改监听端口后需重启 frps。协议开关和绑定的启停不需要重启。

**端口筛选与状态**：从 `v0.73.0-ui.5` 起，签发前会在 `proxyBindAddr` 上试绑定 TCP、UDP，任一不可用就跳过该端口。手动指定不可用端口时不会签发凭据。试绑定不长期占用端口，客户端注册时仍需成功监听，端口不会自动改号。刷新列表时，「隧道运行中」表示对应代理已注册，「等待客户端连接」表示尚无对应代理，「端口冲突」表示其他代理占用该端口。列表不会试绑定端口，不是系统空闲端口清单。

1. 点击 **创建隧道**。首次签发会要求确认：之后八种协议的新建和重连都必须验证凭据，即使撤销所有隧道也不会退回旧模式。
2. 保存 ID 和只展示一次的 Key。frps 只保存 Key 的哈希。私有服务会另发访问端密钥，**不要把注册 Key 交给访问端**。默认只允许同一用户的访问端。
3. 按[客户端快速配置](#windows-客户端快速配置go-版)启用 `store.path`。进入 **frpc → 代理 → 存储 → 新建代理**，粘贴凭据，点击 **识别隧道**。核对地址并设置本地端口。私有服务的代理名由服务端确定。
4. 保存后，可在列表或详情复制地址。**已分配不代表可以访问**，请同时检查运行状态、本地服务和网络。编辑绑定目标前先停止该代理；变更后，客户端需要重新识别并保存。停用和撤销仅阻止后续注册与重连，不会关闭已有连接。

隧道代理不支持负载均衡组、自定义远程端口、额外域名、子域名或按 HTTP 用户路由。客户端配置和存储需保留 Key 以便重连，请妥善保管。原始 TOML 编辑器显示文件原文。

**迁移与备份**：绑定和认证状态保存在启动配置旁的 `<配置文件名>.tunnels.json` 中，例如 `frps.toml.tunnels.json`。请限制访问权限，并在迁移或改名时一并处理这两个文件。绑定文件损坏或不可读时 `frps` 拒绝启动；文件缺失时，下次启动会按未启用隧道认证处理。这与在面板中撤销全部隧道不同。

**兼容性**：八种协议请使用配套的 `v0.73.0-ui.11` 版 frps 和 Go frpc。旧版 TCP/UDP 绑定可继续使用。未签发过隧道时保留旧配置行为。手动配置 TCP 的示例：

```toml
[[proxies]]
name = "local-web"
type = "tcp"
localIP = "127.0.0.1"
localPort = 8080
remotePort = 0
tunnelID = "<服务端签发的 32 位十六进制隧道 ID>"
tunnelKey = "<服务端仅展示一次的 64 位十六进制 Key>"
```

签发或撤销隧道需要使用内置面板、设置 `webServer.password`、通过 `-c` 指定配置文件，并允许 `frps` 在配置目录中创建、替换文件。在线保存端口范围还要求配置是可写且不含模板的普通 TOML 文件。

## 为 frp 做贡献

有关新版控制台和端口分配策略的问题或改进建议，欢迎在[本仓库](https://github.com/Yangshengyi035717/frp)提交 Issue 或 Pull Request。反馈问题时请注明软件版本、操作系统和复现步骤，上传日志或截图前请隐去密码和令牌。

## 关联项目

* [gofrp/plugin](https://github.com/gofrp/plugin) - frp 插件仓库，收录了基于 frp 扩展机制实现的各种插件，满足各种场景下的定制化需求。
* [gofrp/tiny-frpc](https://github.com/gofrp/tiny-frpc) - 基于 ssh 协议实现的 frp 客户端的精简版本(最低约 3.5MB 左右)，支持常用的部分功能，适用于资源有限的设备。

## 赞助本改版

本改版所有功能均可免费使用，赞助完全自愿。赞助将用于界面更新、多语言翻译和版本维护。下方赞助码的收款方是**本改版维护者**，不是上游 frp 项目。

点击下方图片可查看大图，也可以点击两端管理面板顶部的「赞助」查看或保存图片。请使用对应应用扫码，付款前请核对收款方。

| 微信赞赏 | 支付宝 |
| :---: | :---: |
| <a href="web/shared/sponsor/wechat.png"><img src="web/shared/sponsor/wechat.png" width="210" height="210" alt="本改版维护者的微信赞赏码"></a> | <a href="web/shared/sponsor/alipay.png"><img src="web/shared/sponsor/alipay.png" width="210" height="210" alt="本改版维护者的支付宝收款码"></a> |

感谢 [fatedier 和 frp 项目贡献者](https://github.com/fatedier/frp)。如希望直接支持上游开发，请访问 [GitHub Sponsors](https://github.com/sponsors/fatedier)。
