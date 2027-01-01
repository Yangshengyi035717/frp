<p align="center">
  <img src="web/frps/src/assets/icons/logo.svg" width="80" height="80" alt="frp">
</p>

<h1 align="center">frp</h1>

<p align="center">
  <strong>Reach your home NAS, office PC and local development sites through one public server.</strong>
</p>

<p align="center">
  Assign a port or domain in the frps dashboard, then connect your local service with frpc.<br>
  Monitor traffic and logs in your browser, or manage tunnels on Windows without editing TOML.<br>
  <sub>Independent fork of <a href="https://github.com/fatedier/frp">fatedier/frp</a> · English, Simplified Chinese and Japanese · Light and dark themes</sub>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache_2.0-007ec6?style=flat-square" alt="License: Apache 2.0"></a>
  <a href="https://github.com/Yangshengyi035717/frp/releases/latest"><img src="https://img.shields.io/badge/Release-v0.73.0--ui.16-2563eb?style=flat-square&amp;logo=github&amp;logoColor=white" alt="Release: v0.73.0-ui.16"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26-008da8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.26"></a>
  <a href="web/frps/package.json"><img src="https://img.shields.io/badge/Web-Vue_3_%2B_TypeScript-218467?style=flat-square&amp;logo=vuedotjs&amp;logoColor=white" alt="Web: Vue 3 + TypeScript"></a>
  <a href="desktop/README.md"><img src="https://img.shields.io/badge/Desktop-Rust_%C2%B7_Windows_x64-3659b6?style=flat-square&amp;logo=rust&amp;logoColor=white" alt="Desktop: Rust · Windows x64"></a>
</p>

<p align="center">
  <a href="#downloads">Downloads</a> ·
  <a href="#screenshots">Screenshots</a> ·
  <a href="#tunnel-credentials-and-one-to-one-port-bindings">Tunnels</a> ·
  <a href="#go-dashboard-updates">Dashboard updates</a> ·
  <a href="Release.md">Release notes</a> ·
  <a href="#support-this-fork">Sponsor</a> ·
  <a href="README_zh.md">简体中文</a>
</p>

[![frps sign-in page with language and theme controls](doc/pic/ui/login.jpg)](doc/pic/ui/login.jpg)

## Downloads

**Windows desktop app:** [Download frpc Desktop v0.73.0-ui.16 (x64)](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.16/frpc-desktop_0.73.0-ui.16_windows_amd64.zip) · [Setup and troubleshooting (中文)](desktop/README.md). The standalone Rust executable does not need a separate Go client or a TOML file.

**Go v0.73.0-ui.16 (x64):** [Windows ZIP (frpc + frps)](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.16/frp_0.73.0-ui.16_windows_amd64.zip) · [Linux frpc](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.16/frpc_0.73.0-ui.16_linux_amd64.tar.gz) · [Linux frps](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.16/frps_0.73.0-ui.16_linux_amd64.tar.gz) · [SHA-256](https://github.com/Yangshengyi035717/frp/releases/download/v0.73.0-ui.16/SHA256SUMS.txt) · [Dashboard updates](#go-dashboard-updates)

## Screenshots

These screenshots show the Chinese interface with sample data. Both dashboards support light and dark themes. Select an image to view it at full size.

### frpc Desktop · Windows x64

Extract the desktop ZIP and launch `frpc-desktop.exe` on Windows 10/11 with WebView2 Runtime. Issue a tunnel on this fork’s frps (ui.5 or ui.7–ui.16), then enter its host, `bindPort` and `auth.token`. Verify the TLS certificate fingerprint before connecting. The app encrypts settings with Windows DPAPI for the current user.

[![Desktop overview with connection status, latency, live traffic and tunnel controls](doc/pic/ui/frpc-desktop-overview.png)](doc/pic/ui/frpc-desktop-overview.png)

<details>
<summary>First connection, tunnel setup, updates and sponsorship</summary>

[![Connect to frps with the server address, port and token](doc/pic/ui/frpc-desktop-connect.png)](doc/pic/ui/frpc-desktop-connect.png)

Paste the ID and key and select **Identify tunnel**. Check the server-assigned route and enter the local loopback endpoint.

[![Creating a desktop tunnel using the server-bound port](doc/pic/ui/frpc-desktop-tunnel.png)](doc/pic/ui/frpc-desktop-tunnel.png)

**Troubleshooting:** Select **Issues** on the overview to find rejected registrations and changed addresses, including those outside the first five rows. Combine status, protocol and search filters. After fixing a conflict, retry one rejected tunnel without disconnecting the others. Verify changed bindings before adding them again.

[![Desktop tunnel filters and individual retries](doc/pic/ui/frpc-desktop-filters.png)](doc/pic/ui/frpc-desktop-filters.png)

**Connect on launch:** Once you verify the server certificate, you can enable **Connect when the app opens** in server settings. This is off by default and does not start the app with Windows. After a network interruption, you can wait for the countdown, retry now or cancel.

[![Desktop reconnection countdown](doc/pic/ui/frpc-desktop-retry.png)](doc/pic/ui/frpc-desktop-retry.png)

The app checks this fork’s latest stable GitHub release at startup and every 12 hours without interrupting tunnels. Select **Check for updates** (the refresh icon at the top right) to check manually or turn off automatic checks, even before signing in.

**Upgrading from ui.11 or earlier?** Quit the old app, extract the desktop ZIP above and replace `frpc-desktop.exe` manually once. Your settings stay in place. No frps upgrade is required.

**From ui.12 onward**, select **Download update** to see the percentage, bytes received, total size and download speed. Select **Continue in background** to dismiss the dialog. The app verifies the ZIP against GitHub’s SHA-256 digest before extracting the executable automatically.

**Starting in ui.15**, you can see the estimated time remaining and select **Cancel download**. Wait for the current network request to finish before retrying. You cannot cancel verification, extraction or installation. If a later check fails because of a network outage or GitHub rate limit, the verified update remains available to install. The update screenshots show a sample upgrade from ui.15 to ui.16, not a release announcement.

[![Desktop download progress (sample data)](doc/pic/ui/frpc-desktop-update-progress.png)](doc/pic/ui/frpc-desktop-update-progress.png)

Choose **Restart and update** to replace the app and relaunch it. Active tunnels disconnect briefly and the client attempts to reconnect. Choose **Later** to keep forwarding and return to the update from the toolbar. The app needs a writable installation folder and keeps the previous executable there as a `.bak` file.

[![Desktop restart prompt after extraction (sample data)](doc/pic/ui/frpc-desktop-update.png)](doc/pic/ui/frpc-desktop-update.png)

Select **Sponsor** in the top toolbar to view or save the original WeChat and Alipay codes, even offline or before setting up a server. The desktop app does not process payments. Donations are optional.

[![Desktop sponsorship panel with WeChat and Alipay codes](doc/pic/ui/frpc-desktop-sponsor.png)](doc/pic/ui/frpc-desktop-sponsor.png)

</details>

Desktop forwards TCP, UDP, HTTP, HTTPS, TCPMux, STCP and SUDP to local loopback services. Use Go frpc for XTCP, visitors, non-loopback targets or TOML.

### frpc client (Go web dashboard)

Filter proxies by status and check each proxy’s remote address, local address and configuration source.

[![frpc in dark mode showing proxy status, remote addresses and local addresses](doc/pic/ui/frpc.jpg)](doc/pic/ui/frpc.jpg)

In **New Proxy**, enter the ID and key, select **Identify tunnel**, then choose your local service. Copy the resulting address from the list or details.

[![Identify a tunnel and preview its address](doc/pic/ui/frpc-tunnel-proxy.jpg)](doc/pic/ui/frpc-tunnel-proxy.jpg)

[![Remote addresses and service names in the proxy list](doc/pic/ui/frpc-addresses.jpg)](doc/pic/ui/frpc-addresses.jpg)

In **Proxies → Store**, filter by enabled or disabled configuration, type, name, address or domain. Enabled does not mean running. Each tab keeps its own filters when you return from a detail view. Reloading the page clears them.

[![Filtering stored proxies by address and enabled state](doc/pic/ui/frpc-filters.png)](doc/pic/ui/frpc-filters.png)

<details>
<summary>frpc host download progress (sample data)</summary>

[![Checking for updates in the frpc dashboard using sample data](doc/pic/ui/frpc-update.png)](doc/pic/ui/frpc-update.png)

</details>

### frps server

Check connected clients, active proxies and current connections, then compare today’s inbound and outbound traffic.

[![frps in light mode showing server metrics, network traffic and proxy types](doc/pic/ui/frps.jpg)](doc/pic/ui/frps.jpg)

Use **Tunnels** to issue, edit, disable and revoke bindings for all eight protocols. Each registration key is shown once.

[![frps tunnel management with the port range, issued tunnels and revoke controls](doc/pic/ui/frps-tunnels.jpg)](doc/pic/ui/frps-tunnels.jpg)

Search by tunnel ID, port, domain, path or service name, then narrow the results by protocol and status. The list shows matches and total records. A running tunnel can also be outside the allowed range after a policy change.

[![Filtering twelve tunnels to four active HTTP routes](doc/pic/ui/frps-filters.png)](doc/pic/ui/frps-filters.png)

<details>
<summary>frps download progress, saved package and restart confirmation (ui.15 → ui.16 example)</summary>

[![Download speed, time remaining and cancel action on frps](doc/pic/ui/frps-update-progress.png)](doc/pic/ui/frps-update-progress.png)

[![Saved package and restart action on frps (sample data)](doc/pic/ui/frps-update.png)](doc/pic/ui/frps-update.png)

[![Restart and backup confirmation on frps (sample data)](doc/pic/ui/frps-update-confirm.png)](doc/pic/ui/frps-update-confirm.png)

</details>

> **Upgrading to ui.11:** When tunnel authentication is already enabled, previously exempt proxies such as HTTP also need credentials on their next registration. [Plan migration before upgrading](#tunnel-credentials-and-one-to-one-port-bindings).

## What is frp?

frp is a fast reverse proxy that allows you to expose a local server located behind a NAT or firewall to the Internet. It currently supports **TCP** and **UDP**, as well as **HTTP** and **HTTPS** protocols, enabling requests to be forwarded to internal services via domain name.

frp also offers a P2P connect mode.

## Table of Contents

<!-- vim-markdown-toc GFM -->

* [Screenshots](#screenshots)
    * [frpc client](#frpc-client-go-web-dashboard)
    * [frps server](#frps-server)
* [Development Status](#development-status)
* [Architecture](#architecture)
* [Example Usage](#example-usage)
    * [Access your computer in a LAN network via SSH](#access-your-computer-in-a-lan-network-via-ssh)
    * [Multiple SSH services sharing the same port](#multiple-ssh-services-sharing-the-same-port)
    * [Accessing Internal Web Services with Custom Domains in LAN](#accessing-internal-web-services-with-custom-domains-in-lan)
    * [Forward DNS query requests](#forward-dns-query-requests)
    * [Forward Unix Domain Socket](#forward-unix-domain-socket)
    * [Expose a simple HTTP file server](#expose-a-simple-http-file-server)
    * [Enable HTTPS for a local HTTP(S) service](#enable-https-for-a-local-https-service)
    * [Expose your service privately](#expose-your-service-privately)
    * [P2P Mode](#p2p-mode)
* [Features](#features)
    * [Configuration Files](#configuration-files)
    * [Using Environment Variables](#using-environment-variables)
    * [Split Configures Into Different Files](#split-configures-into-different-files)
    * [Server Dashboard](#server-dashboard)
    * [Client Admin UI](#client-admin-ui)
        * [Dynamic Proxy Management (Store)](#dynamic-proxy-management-store)
    * [Go dashboard updates](#go-dashboard-updates)
    * [Monitor](#monitor)
        * [Prometheus](#prometheus)
    * [Authenticating the Client](#authenticating-the-client)
        * [Token Authentication](#token-authentication)
        * [OIDC Authentication](#oidc-authentication)
    * [Encryption and Compression](#encryption-and-compression)
        * [TLS](#tls)
    * [Hot-Reloading frpc configuration](#hot-reloading-frpc-configuration)
    * [Get proxy status from client](#get-proxy-status-from-client)
    * [Live logs and console mirroring](#live-logs-and-console-mirroring)
    * [Only allowing certain ports on the server](#only-allowing-certain-ports-on-the-server)
    * [Port Reuse](#port-reuse)
    * [Bandwidth Limit](#bandwidth-limit)
        * [For Each Proxy](#for-each-proxy)
    * [TCP Stream Multiplexing](#tcp-stream-multiplexing)
    * [Support KCP Protocol](#support-kcp-protocol)
    * [Support QUIC Protocol](#support-quic-protocol)
    * [Connection Pooling](#connection-pooling)
    * [Load balancing](#load-balancing)
    * [Service Health Check](#service-health-check)
    * [Rewriting the HTTP Host Header](#rewriting-the-http-host-header)
    * [Setting other HTTP Headers](#setting-other-http-headers)
    * [Get Real IP](#get-real-ip)
        * [HTTP X-Forwarded-For](#http-x-forwarded-for)
        * [Proxy Protocol](#proxy-protocol)
    * [Require HTTP Basic Auth (Password) for Web Services](#require-http-basic-auth-password-for-web-services)
    * [Custom Subdomain Names](#custom-subdomain-names)
    * [URL Routing](#url-routing)
    * [TCP Port Multiplexing](#tcp-port-multiplexing)
    * [Connecting to frps via PROXY](#connecting-to-frps-via-proxy)
    * [Port range mapping](#port-range-mapping)
    * [Client Plugins](#client-plugins)
    * [Server Manage Plugins](#server-manage-plugins)
    * [SSH Tunnel Gateway](#ssh-tunnel-gateway)
    * [Virtual Network (VirtualNet)](#virtual-network-virtualnet)
* [Feature Gates](#feature-gates)
    * [Available Feature Gates](#available-feature-gates)
    * [Enabling Feature Gates](#enabling-feature-gates)
    * [Feature Lifecycle](#feature-lifecycle)
* [Related Projects](#related-projects)
* [Contributing](#contributing)
* [Support this fork](#support-this-fork)

<!-- vim-markdown-toc -->

## Development Status

See the [release notes for this fork](Release.md) for dashboard and configuration changes. For the core proxy roadmap and plans for v2, see the [upstream project](https://github.com/fatedier/frp#development-status).

## Architecture

<p align="center">
  <img src="/doc/pic/architecture.jpg" alt="architecture" width="760">
</p>

## Example Usage

Download the package for your operating system and architecture from [this fork’s releases](https://github.com/Yangshengyi035717/frp/releases/latest).

Next, place the `frps` binary and server configuration file on Server A, which has a public IP address.

Finally, place the `frpc` binary and client configuration file on Server B, which is located on a LAN that cannot be directly accessed from the public internet.

Some antiviruses improperly mark frpc as malware and delete it. This is due to frp being a networking tool capable of creating reverse proxies. Antiviruses sometimes flag reverse proxies due to their ability to bypass firewall port restrictions. If you are using antivirus, then you may need to whitelist/exclude frpc in your antivirus settings to avoid accidental quarantine/deletion. See [issue 3637](https://github.com/fatedier/frp/issues/3637) for more details.

### Access your computer in a LAN network via SSH

1. Modify `frps.toml` on server A by setting the `bindPort` for frp clients to connect to:

  ```toml
  # frps.toml
  bindPort = 7000
  ```

2. Start `frps` on server A:

  `./frps -c ./frps.toml`

3. Modify `frpc.toml` on server B and set the `serverAddr` field to the public IP address of your frps server:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  serverPort = 7000

  [[proxies]]
  name = "ssh"
  type = "tcp"
  localIP = "127.0.0.1"
  localPort = 22
  remotePort = 6000
  ```

Note that the `localPort` (listened on the client) and `remotePort` (exposed on the server) are used for traffic going in and out of the frp system, while the `serverPort` is used for communication between frps and frpc.

4. Start `frpc` on server B:

  `./frpc -c ./frpc.toml`

5. To access server B from another machine through server A via SSH (assuming the username is `test`), use the following command:

  `ssh -oPort=6000 test@x.x.x.x`

### Multiple SSH services sharing the same port

This example implements multiple SSH services exposed through the same port using a proxy of type tcpmux. Similarly, as long as the client supports the HTTP Connect proxy connection method, port reuse can be achieved in this way.

1. Deploy frps on a machine with a public IP and modify the frps.toml file. Here is a simplified configuration:

  ```toml
  bindPort = 7000
  tcpmuxHTTPConnectPort = 5002
  ```

2. Deploy frpc on the internal machine A with the following configuration:

  ```toml
  serverAddr = "x.x.x.x"
  serverPort = 7000

  [[proxies]]
  name = "ssh1"
  type = "tcpmux"
  multiplexer = "httpconnect"
  customDomains = ["machine-a.example.com"]
  localIP = "127.0.0.1"
  localPort = 22
  ```

3. Deploy another frpc on the internal machine B with the following configuration:

  ```toml
  serverAddr = "x.x.x.x"
  serverPort = 7000

  [[proxies]]
  name = "ssh2"
  type = "tcpmux"
  multiplexer = "httpconnect"
  customDomains = ["machine-b.example.com"]
  localIP = "127.0.0.1"
  localPort = 22
  ```

4. To access internal machine A using SSH ProxyCommand, assuming the username is "test":

  `ssh -o 'proxycommand socat - PROXY:x.x.x.x:%h:%p,proxyport=5002' test@machine-a.example.com`

5. To access internal machine B, the only difference is the domain name, assuming the username is "test":

  `ssh -o 'proxycommand socat - PROXY:x.x.x.x:%h:%p,proxyport=5002' test@machine-b.example.com`

### Accessing Internal Web Services with Custom Domains in LAN

Sometimes we need to expose a local web service behind a NAT network to others for testing purposes with our own domain name.

Unfortunately, we cannot resolve a domain name to a local IP. However, we can use frp to expose an HTTP(S) service.

1. Modify `frps.toml` and set the HTTP port for vhost to 8080:

  ```toml
  # frps.toml
  bindPort = 7000
  vhostHTTPPort = 8080
  ```

  If you want to configure an https proxy, you need to set up the `vhostHTTPSPort`.

2. Start `frps`:

  `./frps -c ./frps.toml`

3. Modify `frpc.toml` and set `serverAddr` to the IP address of the remote frps server. Specify the `localPort` of your web service:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  serverPort = 7000

  [[proxies]]
  name = "web"
  type = "http"
  localPort = 80
  customDomains = ["www.example.com"]
  ```

4. Start `frpc`:

  `./frpc -c ./frpc.toml`

5. Map the A record of `www.example.com` to either the public IP of the remote frps server or a CNAME record pointing to your original domain.

6. Visit your local web service using url `http://www.example.com:8080`.

### Forward DNS query requests

1. Modify `frps.toml`:

  ```toml
  # frps.toml
  bindPort = 7000
  ```

2. Start `frps`:

  `./frps -c ./frps.toml`

3. Modify `frpc.toml` and set `serverAddr` to the IP address of the remote frps server. Forward DNS query requests to the Google Public DNS server `8.8.8.8:53`:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  serverPort = 7000

  [[proxies]]
  name = "dns"
  type = "udp"
  localIP = "8.8.8.8"
  localPort = 53
  remotePort = 6000
  ```

4. Start frpc:

  `./frpc -c ./frpc.toml`

5. Test DNS resolution using the `dig` command:

  `dig @x.x.x.x -p 6000 www.google.com`

### Forward Unix Domain Socket

Expose a Unix domain socket (e.g. the Docker daemon socket) as TCP.

Configure `frps` as above.

1. Start `frpc` with the following configuration:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  serverPort = 7000

  [[proxies]]
  name = "unix_domain_socket"
  type = "tcp"
  remotePort = 6000
  [proxies.plugin]
  type = "unix_domain_socket"
  unixPath = "/var/run/docker.sock"
  ```

2. Test the configuration by getting the docker version using `curl`:

  `curl http://x.x.x.x:6000/version`

### Expose a simple HTTP file server

Expose a simple HTTP file server to access files stored in the LAN from the public Internet.

Configure `frps` as described above, then:

1. Start `frpc` with the following configuration:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  serverPort = 7000

  [[proxies]]
  name = "test_static_file"
  type = "tcp"
  remotePort = 6000
  [proxies.plugin]
  type = "static_file"
  localPath = "/tmp/files"
  stripPrefix = "static"
  httpUser = "abc"
  httpPassword = "abc"
  ```

2. Visit `http://x.x.x.x:6000/static/` from your browser and specify correct username and password to view files in `/tmp/files` on the `frpc` machine.

### Enable HTTPS for a local HTTP(S) service

You may substitute `https2https` for the plugin, and point the `localAddr` to a HTTPS endpoint.

1. Start `frpc` with the following configuration:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  serverPort = 7000

  [[proxies]]
  name = "test_https2http"
  type = "https"
  customDomains = ["test.example.com"]

  [proxies.plugin]
  type = "https2http"
  localAddr = "127.0.0.1:80"
  crtPath = "./server.crt"
  keyPath = "./server.key"
  hostHeaderRewrite = "127.0.0.1"
  requestHeaders.set.x-from-where = "frp"
  ```

2. Visit `https://test.example.com`.

### Expose your service privately

To mitigate risks associated with exposing certain services directly to the public network, STCP (Secret TCP) mode requires a preshared key to be used for access to the service from other clients.

Configure `frps` same as above.

1. Start `frpc` on machine B with the following config. This example is for exposing the SSH service (port 22), and note the `secretKey` field for the preshared key, and that the `remotePort` field is removed here:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  serverPort = 7000

  [[proxies]]
  name = "secret_ssh"
  type = "stcp"
  secretKey = "abcdefg"
  localIP = "127.0.0.1"
  localPort = 22
  ```

2. Start another `frpc` (typically on another machine C) with the following config to access the SSH service with a security key (`secretKey` field):

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  serverPort = 7000

  [[visitors]]
  name = "secret_ssh_visitor"
  type = "stcp"
  serverName = "secret_ssh"
  secretKey = "abcdefg"
  bindAddr = "127.0.0.1"
  bindPort = 6000
  ```

3. On machine C, connect to SSH on machine B, using this command:

  `ssh -oPort=6000 127.0.0.1`

### P2P Mode

**xtcp** is designed to transmit large amounts of data directly between clients. A frps server is still needed, as P2P here only refers to the actual data transmission.

Note that it may not work with all types of NAT devices. You might want to fallback to stcp if xtcp doesn't work.

1. Start `frpc` on machine B, and expose the SSH port. Note that the `remotePort` field is removed:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  serverPort = 7000
  # set up a new stun server if the default one is not available.
  # natHoleStunServer = "xxx"

  [[proxies]]
  name = "p2p_ssh"
  type = "xtcp"
  secretKey = "abcdefg"
  localIP = "127.0.0.1"
  localPort = 22
  ```

2. Start another `frpc` (typically on another machine C) with the configuration to connect to SSH using P2P mode:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  serverPort = 7000
  # set up a new stun server if the default one is not available.
  # natHoleStunServer = "xxx"

  [[visitors]]
  name = "p2p_ssh_visitor"
  type = "xtcp"
  serverName = "p2p_ssh"
  secretKey = "abcdefg"
  bindAddr = "127.0.0.1"
  bindPort = 6000
  # when automatic tunnel persistence is required, set it to true
  keepTunnelOpen = false
  ```

3. On machine C, connect to SSH on machine B, using this command:

  `ssh -oPort=6000 127.0.0.1`

## Features

### Configuration Files

Since v0.52.0, we support TOML, YAML, and JSON for configuration. Please note that INI is deprecated and will be removed in future releases. New features will only be available in TOML, YAML, or JSON. Users wanting these new features should switch their configuration format accordingly.

Read the full example configuration files to find out even more features not described here.

Examples use TOML format, but you can still use YAML or JSON.

These configuration files is for reference only. Please do not use this configuration directly to run the program as it may have various issues.

[Full configuration file for frps (Server)](./conf/frps_full_example.toml)

[Full configuration file for frpc (Client)](./conf/frpc_full_example.toml)

### Using Environment Variables

Environment variables can be referenced in the configuration file, using Go's standard format:

```toml
# frpc.toml
serverAddr = "{{ .Envs.FRP_SERVER_ADDR }}"
serverPort = 7000

[[proxies]]
name = "ssh"
type = "tcp"
localIP = "127.0.0.1"
localPort = 22
remotePort = {{ .Envs.FRP_SSH_REMOTE_PORT }}
```

With the config above, variables can be passed into `frpc` program like this:

```
export FRP_SERVER_ADDR=x.x.x.x
export FRP_SSH_REMOTE_PORT=6000
./frpc -c ./frpc.toml
```

`frpc` will render configuration file template using OS environment variables. Remember to prefix your reference with `.Envs`.

### Split Configures Into Different Files

You can split multiple proxy configs into different files and include them in the main file.

```toml
# frpc.toml
serverAddr = "x.x.x.x"
serverPort = 7000
includes = ["./confd/*.toml"]
```

```toml
# ./confd/test.toml

[[proxies]]
name = "ssh"
type = "tcp"
localIP = "127.0.0.1"
localPort = 22
remotePort = 6000
```

### Server Dashboard

Use the [server overview](#frps-server) to check connected clients, proxy status and traffic. Add the following settings at the top of `frps.toml`, replacing the password placeholder before starting frps:

```toml
webServer.addr = "127.0.0.1"
webServer.port = 7500
webServer.user = "admin"
webServer.password = "<server-dashboard-password>"
```

Open `http://127.0.0.1:7500` on the server and sign in. For remote access, bind to a trusted network interface and enable HTTPS with a certificate for your dashboard hostname:

```toml
webServer.tls.certFile = "server.crt"
webServer.tls.keyFile = "server.key"
```

### Client Admin UI

Use the [client dashboard](#frpc-client-go-web-dashboard) to check proxy status and assigned ports, manage visitors and edit the client configuration. Add the following settings at the top of `frpc.toml` and choose a separate password:

```toml
webServer.addr = "127.0.0.1"
webServer.port = 7400
webServer.user = "admin"
webServer.password = "<client-dashboard-password>"
```

Open `http://127.0.0.1:7400` on the client and sign in. The client and server have independent dashboard accounts. Use the language menu and theme button on either sign-in page or dashboard to adjust the display.

#### Dynamic Proxy Management (Store)

You can dynamically create, update, and delete proxies and visitors at runtime through the Web UI or API, without restarting frpc.

To enable this feature, configure `store.path` to specify a file for persisting the configurations:

```toml
[store]
path = "./db.json"
```

Proxies and visitors managed through the Store are saved to disk and automatically restored on frpc restart. They work alongside proxies defined in the configuration file — Store entries take precedence when names conflict.

### Go dashboard updates

**Starting in ui.14, downloads stay on the host running the dashboard.** For example, an frps executable at `/opt/frp/frps` saves its archive in `/opt/frp/`, regardless of the working directory, config path or browser settings. The frpc dashboard updates only the corresponding Go client.

**First upgrade from ui.13 or earlier:** back up the executable and configuration. Use the previous dashboard’s upgrade action if enabled and restart manually once, or [download the Windows or Linux x64 release](https://github.com/Yangshengyi035717/frp/releases/latest), verify it, replace the executable and restart.

1. **Enable updates.** Set a strong `webServer.password` and use HTTPS for remote access. Set `webServer.allowUpdate = true` at the top level of `frps.toml` or `frpc.toml` and restart that program. By default only version checks are allowed. A single dashboard cannot upgrade a multi-instance `frpc --config_dir` process.
2. **Download.** Sign in to the bundled dashboard, select **Check for updates**, then **Download to server** or **Download to client**. Closing the dialog or browser leaves the download and tunnels running. The dashboard shows the full path after verifying the size and SHA-256 digest. It never overwrites conflicting files.
3. **Restart and update.** Confirm during a maintenance window. The program rechecks the stable release, saved archive, binary version and active configuration file. Only the serving executable is extracted and replaced. The previous executable stays beside it as `<filename>.<old-version>.bak`. Linux re-executes in place, keeping the PID under systemd. On Windows the new process waits for the old one to release its ports. Tunnels briefly disconnect. Sign back in to verify the running version.

**Starting in ui.15**, the dashboard shows the download speed and estimated time remaining. You can cancel a download and start over. A delayed cancellation from another tab cannot stop a new download. Even after a process restart, the next successful version check verifies and reuses a matching archive beside the executable. A network outage or GitHub rate limit during a recheck no longer hides a verified package. **Restart and update** still requires an online release check.

Automatic checks run when the dashboard opens and every 12 hours while open. They never download, install or restart automatically. The setting is per browser. The host needs HTTPS access to `api.github.com` and `release-assets.githubusercontent.com`, the original executable name and a writable program directory supporting hard links. Do not serve this directory as public web content. Inspect and move conflicting files or backups aside before retrying. If the new program starts but fails to serve, stop it, restore the backup under the original name and start it again without overwriting configuration or tunnel storage.

### Monitor

When web server is enabled, frps will save monitor data in cache for 7 days. It will be cleared after process restart.

Both frps and frpc support a separate `metricsServer` listener for health checks and optional profiling, without enabling the dashboard or admin API. It is disabled by default (`metricsServer.port = 0`) and binds to `127.0.0.1` unless configured otherwise.

`/healthz` returns an empty HTTP 200 response without authentication. It checks that the HTTP server is responding; it does not indicate whether frpc is connected to frps or whether proxies are ready.

#### Prometheus

Configure a dedicated listener in `frps.toml`:

```toml
metricsServer.addr = "127.0.0.1"
metricsServer.port = 7501
metricsServer.user = "monitor"
metricsServer.password = "change-me"
# Optional TLS, independent of webServer:
# metricsServer.tls.certFile = "metrics.crt"
# metricsServer.tls.keyFile = "metrics.key"
# Profiling is disabled unless explicitly enabled:
# metricsServer.pprofEnable = true
```

Scrape `http://127.0.0.1:7501/metrics` using these Basic Auth credentials. This automatically enables frps business metrics, even when `webServer` is disabled and `enablePrometheus` is unset. Credentials and TLS are independent of `webServer`; when credentials are configured, both `/metrics` and profiling endpoints require authentication. `/healthz` remains anonymous.

Set `metricsServer.pprofEnable = true` to expose `/debug/pprof/` and profiling endpoints on this listener. `/debug/pprof/cmdline` is excluded. frpc serves `/metrics` on this listener too, with Go runtime metrics only: no proxy, traffic or client data, and the same set of metrics on every platform.

The `/healthz`, `/metrics`, and pprof endpoints on `webServer` are deprecated but remain available. `enablePrometheus = true` still enables the legacy frps `/metrics` endpoint on the dashboard listener. Migrate health probes, Prometheus scrapes, and profiling to `metricsServer`; the dashboard and admin APIs continue to use `webServer`.

### Authenticating the Client

There are 2 authentication methods to authenticate frpc with frps. 

You can decide which one to use by configuring `auth.method` in `frpc.toml` and `frps.toml`, the default one is token.

Configuring `auth.additionalScopes = ["HeartBeats"]` will use the configured authentication method to add and validate authentication on every heartbeat between frpc and frps.

Configuring `auth.additionalScopes = ["NewWorkConns"]` will do the same for every new work connection between frpc and frps.

#### Token Authentication

When specifying `auth.method = "token"` in `frpc.toml` and `frps.toml` - token based authentication will be used.

Make sure to specify the same `auth.token` in `frps.toml` and `frpc.toml` for frpc to pass frps validation

##### Token Source

frp supports reading authentication tokens from external sources using the `tokenSource` configuration. Currently, file-based token source is supported.

**File-based token source:**

```toml
# frpc.toml
auth.method = "token"
auth.tokenSource.type = "file"
auth.tokenSource.file.path = "/path/to/token/file"
```

The token will be read from the specified file at startup. This is useful for scenarios where tokens are managed by external systems or need to be kept separate from configuration files for security reasons.

#### OIDC Authentication

When specifying `auth.method = "oidc"` in `frpc.toml` and `frps.toml` - OIDC based authentication will be used.

OIDC stands for OpenID Connect, and the flow used is called [Client Credentials Grant](https://tools.ietf.org/html/rfc6749#section-4.4).

To use this authentication type - configure `frpc.toml` and `frps.toml` as follows:

```toml
# frps.toml
auth.method = "oidc"
auth.oidc.issuer = "https://example-oidc-issuer.com/"
auth.oidc.audience = "https://oidc-audience.com/.default"
```

```toml
# frpc.toml
auth.method = "oidc"
auth.oidc.clientID = "98692467-37de-409a-9fac-bb2585826f18" # Replace with OIDC client ID
auth.oidc.clientSecret = "oidc_secret"
auth.oidc.audience = "https://oidc-audience.com/.default"
auth.oidc.tokenEndpointURL = "https://example-oidc-endpoint.com/oauth2/v2.0/token"
```

### Encryption and Compression

The features are off by default. You can turn on encryption and/or compression:

```toml
# frpc.toml

[[proxies]]
name = "ssh"
type = "tcp"
localPort = 22
remotePort = 6000
transport.useEncryption = true
transport.useCompression = true
```

#### TLS

Since v0.50.0, the default value of `transport.tls.enable` and `transport.tls.disableCustomTLSFirstByte` has been changed to true, and tls is enabled by default.

For port multiplexing, frp sends a first byte `0x17` to dial a TLS connection. This only takes effect when you set `transport.tls.disableCustomTLSFirstByte` to false.

To **enforce** `frps` to only accept TLS connections - configure `transport.tls.force = true` in `frps.toml`. **This is optional.**

**`frpc` TLS settings:**

```toml
transport.tls.enable = true
transport.tls.certFile = "certificate.crt"
transport.tls.keyFile = "certificate.key"
transport.tls.trustedCaFile = "ca.crt"
```

By default, when neither `transport.tls.trustedCaFile` nor `transport.tls.useSystemCa` is set, `frpc` does not verify the server certificate. Set `transport.tls.useSystemCa = true` to verify it using the host's system CAs. If `trustedCaFile` is also set, its CA certificates are added to the system CA pool; setting only `trustedCaFile` trusts only the CAs in that file. CA loading or certificate verification failures cause the connection to fail without falling back to another trust source or skipping verification.

`useSystemCa` is supported only in `frpc`'s `transport.tls`, and requires `transport.tls.enable = true` unless `transport.protocol = "wss"`. With `wss`, the outer TLS connection is always enabled and verification applies to the TLS endpoint, which may be a reverse proxy. Setting `useSystemCa = true` in `frps`'s `transport.tls` or either process's `webServer.tls` or `metricsServer.tls` is a configuration error.

**`frps` TLS settings:**

```toml
transport.tls.force = true
transport.tls.certFile = "certificate.crt"
transport.tls.keyFile = "certificate.key"
transport.tls.trustedCaFile = "ca.crt"
```

You will need **a root CA cert** and **at least one SSL/TLS certificate**. It **can** be self-signed or regular (such as Let's Encrypt or another SSL/TLS certificate provider).

If you using `frp` via IP address and not hostname, make sure to set the appropriate IP address in the Subject Alternative Name (SAN) area when generating SSL/TLS Certificates.

Given an example:

* Prepare openssl config file. It exists at `/etc/pki/tls/openssl.cnf` in Linux System and `/System/Library/OpenSSL/openssl.cnf` in MacOS, and you can copy it to current path, like `cp /etc/pki/tls/openssl.cnf ./my-openssl.cnf`. If not, you can build it by yourself, like:
```
cat > my-openssl.cnf << EOF
[ ca ]
default_ca = CA_default
[ CA_default ]
x509_extensions = usr_cert
[ req ]
default_bits        = 2048
default_md          = sha256
default_keyfile     = privkey.pem
distinguished_name  = req_distinguished_name
attributes          = req_attributes
x509_extensions     = v3_ca
string_mask         = utf8only
[ req_distinguished_name ]
[ req_attributes ]
[ usr_cert ]
basicConstraints       = CA:FALSE
nsComment              = "OpenSSL Generated Certificate"
subjectKeyIdentifier   = hash
authorityKeyIdentifier = keyid,issuer
[ v3_ca ]
subjectKeyIdentifier   = hash
authorityKeyIdentifier = keyid:always,issuer
basicConstraints       = CA:true
EOF
```

* build ca certificates:
```
openssl genrsa -out ca.key 2048
openssl req -x509 -new -nodes -key ca.key -subj "/CN=example.ca.com" -days 5000 -out ca.crt
```

* build frps certificates:
```
openssl genrsa -out server.key 2048

openssl req -new -sha256 -key server.key \
    -subj "/C=XX/ST=DEFAULT/L=DEFAULT/O=DEFAULT/CN=server.com" \
    -reqexts SAN \
    -config <(cat my-openssl.cnf <(printf "\n[SAN]\nsubjectAltName=DNS:localhost,IP:127.0.0.1,DNS:example.server.com")) \
    -out server.csr

openssl x509 -req -days 365 -sha256 \
	-in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial \
	-extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1,DNS:example.server.com") \
	-out server.crt
```

* build frpc certificates：
```
openssl genrsa -out client.key 2048
openssl req -new -sha256 -key client.key \
    -subj "/C=XX/ST=DEFAULT/L=DEFAULT/O=DEFAULT/CN=client.com" \
    -reqexts SAN \
    -config <(cat my-openssl.cnf <(printf "\n[SAN]\nsubjectAltName=DNS:client.com,DNS:example.client.com")) \
    -out client.csr

openssl x509 -req -days 365 -sha256 \
    -in client.csr -CA ca.crt -CAkey ca.key -CAcreateserial \
	-extfile <(printf "subjectAltName=DNS:client.com,DNS:example.client.com") \
	-out client.crt
```

### Hot-Reloading frpc configuration

The `webServer` fields are required for enabling HTTP API:

```toml
# frpc.toml
webServer.addr = "127.0.0.1"
webServer.port = 7400
```

Then run command `frpc reload -c ./frpc.toml` and wait for about 10 seconds to let `frpc` create or update or remove proxies.

For unchanged proxies using `https2http` or `https2https`, `frpc reload` also rereads
certificate and key files so externally renewed certificates take effect on new
TLS handshakes without interrupting existing connections. Unchanged file contents
leave the certificate untouched. If either file cannot be read or the pair is
invalid, the proxy keeps its previous certificate and reports the error in its
status and logs; reload still succeeds. A successful retry clears the error.
Generated self-signed certificates are unchanged, and Store API updates do not
refresh certificates on unchanged proxies.

**Note that global client parameters won't be modified except 'start'.**

`start` is a global allowlist evaluated after all sources are merged (config file/include/store).
If `start` is non-empty, any proxy or visitor not listed there will not be started, including
entries created via Store API.

`start` is kept mainly for compatibility and is generally not recommended for new configurations.
Prefer per-proxy/per-visitor `enabled`, and keep `start` empty unless you explicitly want this
global allowlist behavior.

You can run command `frpc verify -c ./frpc.toml` before reloading to check if there are config errors.

### Get proxy status from client

Use `frpc status -c ./frpc.toml` to get status of all proxies. The `webServer` fields are required for enabling HTTP API.

### Live logs and console mirroring

In `v0.73.0-ui.4` and later, both `frpc.toml` and `frps.toml` accept these top-level settings:

```toml
log.to = "./frpc.log" # use "./frps.log" on the server
log.console = true
log.level = "info"
log.maxDays = 3
log.disablePrintColor = false
```

Restart the process after editing. Relative paths use the process working directory. File logging keeps daily rotation and retention. Console mirroring defaults to off. With `log.to = "console"` the program prints only once. Use `log.disablePrintColor = true` for plain text on stdout.

Set `webServer.password` and sign in to the built-in dashboard. **Logs** shows up to 1,000 recent entries since startup. Scroll up or pause to freeze the view, resume to catch up, filter by text or severity, and download the filtered results.

Since ui.15, a log request that stalls for 15 seconds is retried automatically from the last entry received. If the history resets after a long pause or service restart, the dashboard warns that some entries may be missing.

The dashboard does not read files or archives; it omits entries over 4 KiB. Shared process logs are unavailable in `frpc --config_dir` mode. Review exports for sensitive data before sharing.

### Only allowing certain ports on the server

`allowPorts` in `frps.toml` is used to avoid abuse of ports:

```toml
# frps.toml
allowPorts = [
  { start = 2000, end = 3000 },
  { single = 3001 },
  { single = 3003 },
  { start = 4000, end = 50000 }
]
```

Before the first tunnel is issued, legacy TCP and UDP configurations can request a fixed port within the list or let frps choose one.
In the frps dashboard, open **Overview → Port ranges**, enter a list such as `20000-20099,21000` and select **Automatic only**.

Click **Save and apply**. Once frps writes `allowPorts` and `autoAssignPortsOnly` to disk, the new rules apply immediately to new and re-registering TCP and UDP proxies, without a restart. Existing proxies keep their ports and connections.

Direct saving requires the built-in dashboard, a configured `webServer.password` and a writable, non-templated TOML file selected with `-c`. The frps process must also be able to create and replace files in its configuration directory.

frps does not watch the file for changes. After a manual edit, reopen **Port ranges** and click **Save and apply** to apply a valid, non-empty port list and its assignment mode. In read-only mode, update the file using the TOML snippet and restart frps.

To configure this manually, add `autoAssignPortsOnly = true` at the top level of `frps.toml`
alongside a non-empty `allowPorts`. Clients must then omit `remotePort` or set it to `0`.
Fixed requests are rejected even inside the list. If no port can be allocated, the proxy fails to start
instead of binding outside the pool. Check the assigned port in the dashboard or with `frpc status`.

### Tunnel credentials and one-to-one port bindings

In **frps → Overview → Tunnels**, choose the resource to bind to one ID and key:

| Type | Binding | What to use |
| --- | --- | --- |
| TCP / UDP | One exclusive port in `allowPorts`, automatic if blank | Host and port, including bracketed IPv6 |
| HTTP | `vhostHTTPPort`, domain and path prefix (default `/`) | HTTP URL including the path |
| HTTPS | `vhostHTTPSPort` and domain | HTTPS URL, with TLS provided by the local service |
| TCPMux | `tcpmuxHTTPConnectPort` and domain | HTTP CONNECT listener and target domain, not a browser URL |
| STCP / SUDP / XTCP | Private service name | No public address. Configure a Go visitor with `serverName` and the separate visitor key as `secretKey`. |

Configure DNS, certificates and firewall rules separately. Changing shared listeners requires restarting frps. Binding and protocol policy changes take effect immediately for new registrations.

**Port selection and status.** Starting with `v0.73.0-ui.5`, frps checks that both TCP and UDP can bind on `proxyBindAddr` before issuing credentials. It skips unavailable ports in automatic mode and rejects unavailable manual choices. These checks do not hold sockets open. The proxy must still bind its assigned port at registration; frps never silently changes the binding. Refreshing the list shows whether the proxy is active, waiting for a client, or in conflict with another proxy. Listing does not probe OS sockets.

1. Select **Create tunnel**. Confirm the first issuance: all eight protocols now require credentials for new registrations and reconnects, even after revoking the last binding.
2. Save the ID and one-time key. Only the hash is stored on frps. For private services share the separate visitor key, never the registration key. Visitors must use the same user by default.
3. Enable `store.path` at the top level of frpc.toml and restart frpc. Go to **Proxies → Store → New Proxy**, enter the ID and key, select **Identify tunnel**, and set the local endpoint. For a private service, the service name also determines the proxy name.
4. Copy the address from the proxy list or details. An assignment does not guarantee reachability. Check the running state, backend service and network. Stop the proxy before changing its binding, then identify it again. Disabling or revoking does not terminate existing connections.

Tunnel proxies cannot use load balancing groups, a nonzero `remotePort`, extra domains, subdomains or HTTP user routing. Protect local config and store files, which retain the key for reconnects.

**Migration and backup.** Bindings and the enforcement state live beside the startup config in `<config-file>.tunnels.json` (for example, `frps.toml.tunnels.json`). Restrict access, back it up and move or rename it together with the config. A corrupt or unreadable file prevents `frps` from starting. A missing file makes the next startup behave as if no tunnel had been issued. This is different from revoking all tunnels through the dashboard.

**Compatibility.** Use matching ui.11 frps and Go frpc for all protocols. Existing TCP/UDP bindings remain valid. Legacy behavior is preserved until the first issuance. Example for a manually configured TCP proxy:

```toml
[[proxies]]
name = "local-web"
type = "tcp"
localIP = "127.0.0.1"
localPort = 8080
remotePort = 0
tunnelID = "<32-character hexadecimal tunnel ID issued by frps>"
tunnelKey = "<64-character hexadecimal Key shown once by frps>"
```

Issuing or revoking tunnels requires the built-in dashboard, a configured `webServer.password`, a configuration file selected with `-c` and permission to create and replace files in that directory. Saving port ranges also requires a writable, non-templated TOML file.

### Port Reuse

`vhostHTTPPort` and `vhostHTTPSPort` in frps can use same port with `bindPort`. frps will detect the connection's protocol and handle it correspondingly.

What you need to pay attention to is that if you want to configure `vhostHTTPSPort` and `bindPort` to the same port, you need to first set `transport.tls.disableCustomTLSFirstByte` to false.

We would like to try to allow multiple proxies bind a same remote port with different protocols in the future.

### Bandwidth Limit

#### For Each Proxy

```toml
# frpc.toml

[[proxies]]
name = "ssh"
type = "tcp"
localPort = 22
remotePort = 6000
transport.bandwidthLimit = "1MB"
```

Set `transport.bandwidthLimit` in each proxy's configure to enable this feature. Supported units are `MB` and `KB`.

Set `transport.bandwidthLimitMode` to `client` or `server` to limit bandwidth on the client or server side. Default is `client`.

### TCP Stream Multiplexing

frp supports tcp stream multiplexing since v0.10.0 like HTTP2 Multiplexing, in which case all logic connections to the same frpc are multiplexed into the same TCP connection.

You can disable this feature by modify `frps.toml` and `frpc.toml`:

```toml
# frps.toml and frpc.toml, must be same
transport.tcpMux = false
```

### Support KCP Protocol

KCP is a fast and reliable protocol that can achieve the transmission effect of a reduction of the average latency by 30% to 40% and reduction of the maximum delay by a factor of three, at the cost of 10% to 20% more bandwidth wasted than TCP.

KCP mode uses UDP as the underlying transport. Using KCP in frp:

1. Enable KCP in frps:

  ```toml
  # frps.toml
  bindPort = 7000
  # Specify a UDP port for KCP.
  kcpBindPort = 7000
  ```

  The `kcpBindPort` number can be the same number as `bindPort`, since `bindPort` field specifies a TCP port.

2. Configure `frpc.toml` to use KCP to connect to frps:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  # Same as the 'kcpBindPort' in frps.toml
  serverPort = 7000
  transport.protocol = "kcp"
  ```

### Support QUIC Protocol

QUIC is a new multiplexed transport built on top of UDP.

Using QUIC in frp:

1. Enable QUIC in frps:

  ```toml
  # frps.toml
  bindPort = 7000
  # Specify a UDP port for QUIC.
  quicBindPort = 7000
  ```

  The `quicBindPort` number can be the same number as `bindPort`, since `bindPort` field specifies a TCP port.

2. Configure `frpc.toml` to use QUIC to connect to frps:

  ```toml
  # frpc.toml
  serverAddr = "x.x.x.x"
  # Same as the 'quicBindPort' in frps.toml
  serverPort = 7000
  transport.protocol = "quic"
  ```

### Connection Pooling

By default, frps creates a new frpc connection to the backend service upon a user request. With connection pooling, frps keeps a certain number of pre-established connections, reducing the time needed to establish a connection.

This feature is suitable for a large number of short connections.

1. Configure the limit of pool count each proxy can use in `frps.toml`:

  ```toml
  # frps.toml
  transport.maxPoolCount = 5
  ```

2. Enable and specify the number of connection pool:

  ```toml
  # frpc.toml
  transport.poolCount = 1
  ```

### Load balancing

Load balancing is supported by `group`.

This feature is only available for types `tcp`, `http`, `tcpmux` now.

```toml
# frpc.toml

[[proxies]]
name = "test1"
type = "tcp"
localPort = 8080
remotePort = 80
loadBalancer.group = "web"
loadBalancer.groupKey = "123"

[[proxies]]
name = "test2"
type = "tcp"
localPort = 8081
remotePort = 80
loadBalancer.group = "web"
loadBalancer.groupKey = "123"
```

`loadBalancer.groupKey` is used for authentication.

Connections to port 80 will be dispatched to proxies in the same group randomly.

For type `tcp`, `remotePort` in the same group should be the same.

For type `http`, `customDomains`, `subdomain`, `locations` should be the same.

### Service Health Check

Health check feature can help you achieve high availability with load balancing.

Add `healthCheck.type = "tcp"` or `healthCheck.type = "http"` to enable health check.

With health check type **tcp**, the service port will be pinged (TCPing):

```toml
# frpc.toml

[[proxies]]
name = "test1"
type = "tcp"
localPort = 22
remotePort = 6000
# Enable TCP health check
healthCheck.type = "tcp"
# TCPing timeout seconds
healthCheck.timeoutSeconds = 3
# If health check failed 3 times in a row, the proxy will be removed from frps
healthCheck.maxFailed = 3
# A health check every 10 seconds
healthCheck.intervalSeconds = 10
```

With health check type **http**, an HTTP request will be sent to the service and an HTTP 2xx OK response is expected:

```toml
# frpc.toml

[[proxies]]
name = "web"
type = "http"
localIP = "127.0.0.1"
localPort = 80
customDomains = ["test.example.com"]
# Enable HTTP health check
healthCheck.type = "http"
# frpc will send a GET request to '/status'
# and expect an HTTP 2xx OK response
healthCheck.path = "/status"
healthCheck.timeoutSeconds = 3
healthCheck.maxFailed = 3
healthCheck.intervalSeconds = 10
```

### Rewriting the HTTP Host Header

By default frp does not modify the tunneled HTTP requests at all as it's a byte-for-byte copy.

However, speaking of web servers and HTTP requests, your web server might rely on the `Host` HTTP header to determine the website to be accessed. frp can rewrite the `Host` header when forwarding the HTTP requests, with the `hostHeaderRewrite` field:

```toml
# frpc.toml

[[proxies]]
name = "web"
type = "http"
localPort = 80
customDomains = ["test.example.com"]
hostHeaderRewrite = "dev.example.com"
```

The HTTP request will have the `Host` header rewritten to `Host: dev.example.com` when it reaches the actual web server, although the request from the browser probably has `Host: test.example.com`.

### Setting other HTTP Headers

Similar to `Host`, You can override other HTTP request and response headers with proxy type `http`.

```toml
# frpc.toml

[[proxies]]
name = "web"
type = "http"
localPort = 80
customDomains = ["test.example.com"]
hostHeaderRewrite = "dev.example.com"
requestHeaders.set.x-from-where = "frp"
responseHeaders.set.foo = "bar"
```

In this example, it will set header `x-from-where: frp` in the HTTP request and `foo: bar` in the HTTP response.

### Get Real IP

#### HTTP X-Forwarded-For

This feature is for `http` proxies or proxies with the `https2http` and `https2https` plugins enabled.

You can get user's real IP from HTTP request headers `X-Forwarded-For`.

#### Proxy Protocol

frp supports Proxy Protocol to send user's real IP to local services.

Here is an example for https service:

```toml
# frpc.toml

[[proxies]]
name = "web"
type = "https"
localPort = 443
customDomains = ["test.example.com"]

# now v1 and v2 are supported
transport.proxyProtocolVersion = "v2"
```

You can enable Proxy Protocol support in nginx to expose user's real IP in HTTP header `X-Real-IP`, and then read `X-Real-IP` header in your web service for the real IP.

### Require HTTP Basic Auth (Password) for Web Services

Anyone who can guess your tunnel URL can access your local web server unless you protect it with a password.

This enforces HTTP Basic Auth on all requests with the username and password specified in frpc's configure file.

It can only be enabled when proxy type is http.

```toml
# frpc.toml

[[proxies]]
name = "web"
type = "http"
localPort = 80
customDomains = ["test.example.com"]
httpUser = "abc"
httpPassword = "abc"
```

Visit `http://test.example.com` in the browser and now you are prompted to enter the username and password.

### Custom Subdomain Names

It is convenient to use `subdomain` configure for http and https types when many people share one frps server.

```toml
# frps.toml
subDomainHost = "frps.com"
```

Resolve `*.frps.com` to the frps server's IP. This is usually called a Wildcard DNS record.

```toml
# frpc.toml

[[proxies]]
name = "web"
type = "http"
localPort = 80
subdomain = "test"
```

Now you can visit your web service on `test.frps.com`.

Note that if `subdomainHost` is not empty, `customDomains` should not be the subdomain of `subdomainHost`.

### URL Routing

frp supports forwarding HTTP requests to different backend web services by url routing.

`locations` specifies the prefix of URL used for routing. frps first searches for the most specific prefix location given by literal strings regardless of the listed order.

```toml
# frpc.toml

[[proxies]]
name = "web01"
type = "http"
localPort = 80
customDomains = ["web.example.com"]
locations = ["/"]

[[proxies]]
name = "web02"
type = "http"
localPort = 81
customDomains = ["web.example.com"]
locations = ["/news", "/about"]
```

HTTP requests with URL prefix `/news` or `/about` will be forwarded to **web02** and other requests to **web01**.

### TCP Port Multiplexing

frp supports receiving TCP sockets directed to different proxies on a single port on frps, similar to `vhostHTTPPort` and `vhostHTTPSPort`.

The only supported TCP port multiplexing method available at the moment is `httpconnect` - HTTP CONNECT tunnel.

When setting `tcpmuxHTTPConnectPort` to anything other than 0 in frps, frps will listen on this port for HTTP CONNECT requests.

The host of the HTTP CONNECT request will be used to match the proxy in frps. Proxy hosts can be configured in frpc by configuring `customDomains` and / or `subdomain` under `tcpmux` proxies, when `multiplexer = "httpconnect"`.

For example:

```toml
# frps.toml
bindPort = 7000
tcpmuxHTTPConnectPort = 1337
```

```toml
# frpc.toml
serverAddr = "x.x.x.x"
serverPort = 7000

[[proxies]]
name = "proxy1"
type = "tcpmux"
multiplexer = "httpconnect"
customDomains = ["test1"]
localPort = 80

[[proxies]]
name = "proxy2"
type = "tcpmux"
multiplexer = "httpconnect"
customDomains = ["test2"]
localPort = 8080
```

In the above configuration - frps can be contacted on port 1337 with an HTTP CONNECT header such as:

```
CONNECT test1 HTTP/1.1\r\n\r\n
```
and the connection will be routed to `proxy1`.

### Connecting to frps via PROXY

frpc can connect to frps through proxy if you set OS environment variable `HTTP_PROXY`, or if `transport.proxyURL` is set in frpc.toml file.

It only works when protocol is tcp.

```toml
# frpc.toml
serverAddr = "x.x.x.x"
serverPort = 7000
transport.proxyURL = "http://user:pwd@192.168.1.128:8080"
```

### Port range mapping

*Added in v0.56.0*

We can use the range syntax of Go template combined with the built-in `parseNumberRangePair` function to achieve port range mapping.

The following example, when run, will create 8 proxies named `test-6000, test-6001 ... test-6007`, each mapping the remote port to the local port.

```
{{- range $_, $v := parseNumberRangePair "6000-6006,6007" "6000-6006,6007" }}
[[proxies]]
name = "tcp-{{ $v.First }}"
type = "tcp"
localPort = {{ $v.First }}
remotePort = {{ $v.Second }}
{{- end }}
```

### Client Plugins

frpc only forwards requests to local TCP or UDP ports by default.

Plugins are used for providing rich features. There are built-in plugins such as `unix_domain_socket`, `http_proxy`, `socks5`, `static_file`, `http2https`, `https2http`, `https2https` and you can see [example usage](#example-usage).

Using plugin **http_proxy**:

```toml
# frpc.toml

[[proxies]]
name = "http_proxy"
type = "tcp"
remotePort = 6000
[proxies.plugin]
type = "http_proxy"
httpUser = "abc"
httpPassword = "abc"
```

`httpUser` and `httpPassword` are configuration parameters used in `http_proxy` plugin.

### Server Manage Plugins

Read the [document](/doc/server_plugin.md).

Find more plugins in [gofrp/plugin](https://github.com/gofrp/plugin).

### SSH Tunnel Gateway

*added in v0.53.0*

frp supports listening to an SSH port on the frps side and achieves TCP protocol proxying through the SSH -R protocol, without relying on frpc.

```toml
# frps.toml
sshTunnelGateway.bindPort = 2200
```

When running `./frps -c frps.toml`, a private key file named `.autogen_ssh_key` will be automatically created in the current working directory. This generated private key file will be used by the SSH server in frps.

Executing the command

```bash
ssh -R :80:127.0.0.1:8080 v0@{frp address} -p 2200 tcp --proxy_name "test-tcp" --remote_port 9090
```

sets up a proxy on frps that forwards the local 8080 service to the port 9090.

```bash
frp (via SSH) (Ctrl+C to quit)

User:
ProxyName: test-tcp
Type: tcp
RemoteAddress: :9090
```

This is equivalent to:

```bash
frpc tcp --proxy_name "test-tcp" --local_ip 127.0.0.1 --local_port 8080 --remote_port 9090
```

Please refer to this [document](/doc/ssh_tunnel_gateway.md) for more information.

### Virtual Network (VirtualNet)

*Alpha feature added in v0.62.0*

The VirtualNet feature enables frp to create and manage virtual network connections between clients and visitors through a TUN interface. This allows for IP-level routing between machines, extending frp beyond simple port forwarding to support full network connectivity.

For detailed information about configuration and usage, please refer to the [VirtualNet documentation](/doc/virtual_net.md).

## Feature Gates

frp supports feature gates to enable or disable experimental features. This allows users to try out new features before they're considered stable.

### Available Feature Gates

| Name | Stage | Default | Description |
|------|-------|---------|-------------|
| VirtualNet | ALPHA | false | Virtual network capabilities for frp |

### Enabling Feature Gates

To enable an experimental feature, add the feature gate to your configuration:

```toml
featureGates = { VirtualNet = true }
```

### Feature Lifecycle

Features typically go through three stages:
1. **ALPHA**: Disabled by default, may be unstable
2. **BETA**: May be enabled by default, more stable but still evolving
3. **GA (Generally Available)**: Enabled by default, ready for production use

## Related Projects

* [gofrp/plugin](https://github.com/gofrp/plugin) - A repository for frp plugins that contains a variety of plugins implemented based on the frp extension mechanism, meeting the customization needs of different scenarios.
* [gofrp/tiny-frpc](https://github.com/gofrp/tiny-frpc) - A lightweight version of the frp client (around 3.5MB at minimum) implemented using the ssh protocol, supporting some of the most commonly used features, suitable for devices with limited resources.

## Contributing

For changes to these dashboards or the port allocation policy, open an issue or pull request in [this fork](https://github.com/Yangshengyi035717/frp). Include the version, operating system and steps to reproduce the problem. Remove credentials from logs and screenshots before sharing them.

## Support this fork

All features are free to use. If you find this fork helpful, you can make a voluntary contribution toward dashboard updates, translations and release maintenance. The codes below support the maintainer of **this fork**, not the upstream project.

Select a code below to view it at full size, or choose **Sponsor** in the top navigation of either dashboard to view or save the images. Scan with the matching app and check the recipient before paying.

| WeChat Pay | Alipay |
| :---: | :---: |
| <a href="web/shared/sponsor/wechat.png"><img src="web/shared/sponsor/wechat.png" width="210" height="210" alt="WeChat appreciation code for this fork"></a> | <a href="web/shared/sponsor/alipay.png"><img src="web/shared/sponsor/alipay.png" width="210" height="210" alt="Alipay payment code for this fork"></a> |

Thanks to [fatedier and the frp contributors](https://github.com/fatedier/frp). To support upstream development directly, use [GitHub Sponsors](https://github.com/sponsors/fatedier).
