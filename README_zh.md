# frp · 服务端与客户端 Web 控制台

**[下载最新版本](https://github.com/Yangshengyi035717/frp/releases/latest)** · [更新说明](Release.md) · [界面预览](#界面预览) · [赞助本改版](#赞助本改版) · [English](README.md)

[Yangshengyi035717/frp](https://github.com/Yangshengyi035717/frp) 是基于 [fatedier/frp](https://github.com/fatedier/frp) 的独立改版。服务端（`frps`）和客户端（`frpc`）都内置了新版登录页和管理面板，支持简体中文、English、日本語，可切换明暗主题。

## 界面预览

以下截图使用示例数据，点击图片可查看原图。客户端和服务端都支持明暗主题。

### frpc 客户端

在代理列表中按运行状态筛选隧道，查看每个代理的远程地址、本地地址和配置来源。

[![frpc 深色主题：代理状态、远程地址与本地地址](doc/pic/ui/frpc.jpg)](doc/pic/ui/frpc.jpg)

### frps 服务端

在概览中查看在线客户端、活跃代理、当前连接数，以及当天的入站和出站流量。

[![frps 浅色主题：服务端概览、网络流量与代理类型分布](doc/pic/ui/frps.jpg)](doc/pic/ui/frps.jpg)

<details>
<summary>查看新版登录页（以 frps 为例）</summary>

[![frps 登录页：语言选择、主题切换和登录表单](doc/pic/ui/login.jpg)](doc/pic/ui/login.jpg)

</details>

> **[v0.73.0-ui.2](https://github.com/Yangshengyi035717/frp/releases/tag/v0.73.0-ui.2) 新增**：在服务端概览中点击「刷新」旁的「端口范围」，即可[配置远程端口自动分配](#仅从指定范围自动分配远程端口)。两端顶部导航也新增了「赞助」入口。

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

进入 **frps → 概览 → 端口范围**（刷新按钮旁），填写 `20000-20099,21000`，打开「仅自动分配」并保存。保存只更新配置文件，需手动重启 `frps` 才能生效。重启前可在同一窗口对比当前和待生效的设置。

直接保存需要使用内置面板、设置 `webServer.password`，并通过 `-c` 指定普通可写的 TOML 文件。服务进程还需要在配置目录中创建和替换文件的权限。只读模式可生成配置片段供手动填写。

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

重启服务端并重新连接客户端后，通过管理面板或 `frpc status -c frpc.toml` 查看实际分配的端口。
开启此模式必须提供合法的非空端口池。即使在池内，客户端也不能指定固定端口；无法分配时代理启动失败，不会改用范围外的端口。
默认不开启此模式，此时仍可在 `allowPorts` 内指定固定端口。该设置不改变控制端口、管理端口或 HTTP/HTTPS 监听端口。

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
