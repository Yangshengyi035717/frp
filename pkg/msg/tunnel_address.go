// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.
package msg

import (
	"net"
	"strconv"
	"strings"
)

// TunnelAddress formats an assigned host route. CONNECT requires a proxy,
// not a browser URL. Private tunnels have no public endpoint.
func TunnelAddress(protocol, domain, path string, port int) string {
	host := strings.Trim(domain, "[]")
	if !(protocol == "http" && port == 80 || protocol == "https" && port == 443) {
		host = net.JoinHostPort(host, strconv.Itoa(port))
	} else if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if protocol == "tcpmux" {
		return host
	}
	return protocol + "://" + host + path
}
