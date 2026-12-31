# frpc Desktop · Windows x64

[下载 v0.73.0-ui.15 桌面版](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.15/frpc-desktop_0.73.0-ui.15_windows_amd64.zip) · [最新发布](https://github.com/Yangshengyi035717/frp/releases/latest) · [界面预览](https://github.com/Yangshengyi035717/frp#screenshots) · [服务端配置说明](https://github.com/Yangshengyi035717/frp/blob/main/README_zh.md)

这是配合 **Yangshengyi035717/frp** 服务端使用的独立 Rust 客户端。网络转发由桌面进程自己完成，不启动 `frpc.exe`、不读取 `frpc.toml`，也不占用本地 Web 管理端口。界面和插画都在 EXE 内。

## 第一次连接

1. 在 Windows 10/11 x64 上解压 `frpc-desktop_<版本>_windows_amd64.zip`，双击 `frpc-desktop.exe`。系统需要 [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)。
2. 在 **frps → 概览 → 隧道管理** 创建隧道，保存 ID 和仅展示一次的 Key。TCP/UDP 需要端口范围；HTTP、HTTPS、TCPMux 需要启用对应的共享入口。首次签发后所有协议下次注册都需要凭据。
3. 桌面端填写服务器 IP 或域名、`bindPort`（一般是 `7000`）、`auth.token`，点击 **保存并连接**。不要填面板端口、管理密码、协议前缀或网址路径。
4. 首次连接请通过可信渠道向管理员核对证书 SHA-256 指纹。核对一致再点 **确认指纹并连接**。默认自签证书可能随服务端重启而变更；客户端不会自动接受新证书。
5. 点击 **新建隧道**，粘贴 ID、Key，点 **识别隧道**。核对协议与地址，填写名称和实际运行的本地服务地址，例如 `127.0.0.1:8080`，点 **创建并启用**。私有服务名自动填入且不可修改。
6. 等待状态变成 **运行中**。点击远程访问地址旁的按钮即可复制。TCPMux 需通过 HTTP CONNECT 访问。STCP、SUDP 显示私有服务名，需 Go 版访问端和单独的访问端密钥。确认目标服务确实在监听，并仅对需要访问的来源开放相应端口。运行中表示服务端已注册，不表示本机应用一定可用。

## 日常操作

- **赞助**：点击顶部工具栏的「赞助」，无需连接或配置服务器，即可离线查看微信赞赏码和支付宝收款码，或保存 PNG 原图。赞助完全自愿，客户端不处理付款。扫码后请核对收款方。
- **概览**：查看当前连接时长、心跳往返延迟、最近 1 或 5 分钟的收发速率，以及本次会话双向有效载荷总量。断开后统计重置。
- **隧道管理**：按状态、协议、名称、ID、端口或地址组合筛选，暂停、启用、修改本地目标或移除。编辑运行中的隧道会重新注册并中断该隧道现有连接。移除只删除本机记录，不会撤销服务端凭据。更换服务器前需先移除本机记录，请提前保管凭据。
- **排查异常**：概览中的「异常」汇总所有隧道，不限于首页显示的五条。「注册失败」时先检查名称冲突、端口占用和服务端授权，再点击该行「重试」。若提示「地址已变化」，请先联系管理员核对绑定并保管凭据，再移除旧记录、重新添加。
- **运行日志**：查看最近 300 条内存事件，可暂停显示、筛选、导出当前结果。日志不含令牌和 Key，但隧道名仍可能包含业务信息。
- **设置**：右上角可切换简体中文、English、日本語和明暗主题。连接参数、凭据、停用状态和偏好用当前 Windows 账户的 DPAPI 加密保存至 `%LOCALAPPDATA%\frpc-desktop\profile.dpapi`。不要把该文件当作跨机器备份。
- **断开与重连**：网络中断后，重试间隔从 2 秒递增至 30 秒。概览显示倒计时，可点「立即重试」或「取消」。手动断开、认证失败或证书变化时不会继续重试。关闭窗口会退出并停止转发。
- **自动连接**：核对过服务器证书后，可在右上角「服务器设置」打开「打开客户端时自动连接」。默认关闭，切换时立即保存，不会重连当前会话或修改 Windows 自启项。更换服务器地址或端口后自动关闭。更新重启优先恢复更新前的连接状态；若更新前已手动断开，本次重启仍保持离线。

## 检查更新

从 `v0.73.0-ui.9` 起，桌面端默认在启动时和此后每 12 小时检查一次更新。点击右上角「检查更新」（刷新图标）可关闭自动检查或手动检查，未登录也能使用。检查在后台进行，发现新版只提示，不中断隧道。

客户端只查询 [Yangshengyi035717/frp 的 GitHub Releases 最新正式版](https://github.com/Yangshengyi035717/frp/releases/latest)，按 `vX.Y.Z-ui.N` 的四段数字依次比较版本，只匹配该版本的 Windows x64 桌面 ZIP。检查和下载都不会上传服务器或隧道配置。

**ui.11 及更早版本**没有自动解压功能。第一次升级到 ui.12 或更高版本时，请下载本页顶部的桌面包，退出旧版，手动解压并替换 `frpc-desktop.exe`。原有配置不变，无需升级 frps。

从 **ui.12** 开始：

1. 点击「下载新版」，查看进度条、百分比、已下载大小、总大小和速度。点击「后台继续」可收起弹窗，主窗口顶部仍会显示进度。请勿退出客户端。
2. 客户端核对 GitHub 提供的 SHA-256，将 ZIP 保存在 `%LOCALAPPDATA%/frpc-desktop/updates`，并将 `frpc-desktop.exe` 自动解压到对应版本的子目录。校验和解压不会断开隧道。
3. 选择「立即重启更新」后，客户端再次核对更新包和解压文件，替换程序并重新启动。转发会短暂中断；原先在线的客户端会尝试恢复连接，手动断开的客户端保持离线。选择「稍后再说」可继续使用旧版，稍后从右上角「检查更新」重新打开。

**ui.15 新增**：下载时根据最近的速度估算剩余时间。点击「取消下载」后，客户端会等当前网络请求结束再停止，此时可重新下载。校验、解压和安装期间不能取消。更新就绪后仍可手动检查新版；若暂时无法连接 GitHub 或请求被限流，已校验的更新仍可安装。

程序目录需要写入权限。若替换失败，可点「打开文件夹」，退出客户端后将已解压的 EXE 复制到原程序目录。旧程序备份为 `frpc-desktop-<旧版本>-<随机标识>.bak`。如需回退，先退出客户端，移开新版，将备份改回原程序名；确认新版正常后可手动清理备份。

从 `v0.73.0-ui.14` 起提供的[主机下载与重启更新](https://github.com/Yangshengyi035717/frp/blob/main/README_zh.md#go-版面板检查更新)仅适用于 Go 版 frpc 和 frps。Rust 桌面端仍按上述步骤更新，无需设置 `webServer.allowUpdate`。

## 兼容范围与排查

- 推荐使用配套 **frps ui.11 至 ui.15**，要求隧道认证、Token、TLS 和 TCP 多路复用。旧版服务器仅能识别 TCP/UDP。桌面端支持 TCP、UDP、HTTP、HTTPS、TCPMux、STCP、SUDP 到本机 `127.0.0.1` 或 `[::1]`，不提供 XTCP 的点对点协商。XTCP、访问端、插件、其他主机地址、OIDC 和 TOML 配置请用 Go 版。
- **证书变化**：客户端固定叶证书指纹，而非通过公共 CA 和主机名判定。建议管理员使用固定的服务端证书。若有证书文件，可在服务器运行 `openssl x509 -in frps.crt -noout -fingerprint -sha256`，忽略冒号后比对。若无法核实变化原因，请取消连接。
- **隧道认证未开启**：确认使用本改版的 frps，且已经签发隧道，再断开重连。**认证失败**：核对 `auth.token`。**注册失败**：检查名称是否重复、是否有旧客户端占用同一绑定、凭据是否撤销、端口是否仍在允许范围。
- **UDP**：与服务端一样受 UDP 报文和 FRP 消息大小限制。桌面端使用 v1 消息帧，编码后的 JSON 上限为 10,240 字节，不适合超大数据报。

## 从源码构建与测试

在 Windows x64 安装 Rust stable MSVC 工具链、Visual Studio C++ Build Tools 和 Windows SDK，在仓库根目录执行：

```powershell
cargo test --manifest-path "desktop/Cargo.toml" --release --locked
cargo build --manifest-path "desktop/Cargo.toml" --release --locked
& "./desktop/target/release/frpc-desktop.exe"
```

可选联调：先准备本改版带内嵌面板的 `frps.exe`。以下测试启动临时回环服务，使用临时令牌和随机端口，自动验证签发、指纹、七种协议注册、TCP/UDP/HTTP 转发、启停和重连，不读取现有 frps 配置。

```powershell
$env:FRPS_TEST_BIN = (Resolve-Path -LiteralPath "./bin/frps.exe").Path
cargo test --manifest-path "desktop/Cargo.toml" --release --locked frps_round_trip -- --ignored
```
