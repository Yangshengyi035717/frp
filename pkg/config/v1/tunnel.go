// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package v1

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"slices"

	"github.com/fatedier/frp/pkg/msg"
)

func (a *TunnelAuth) GetTunnelAuth() *TunnelAuth { return a }

// ProxyTunnel returns nil for extensions that do not implement tunnel credentials.
func ProxyTunnel(c ProxyConfigurer) *TunnelAuth {
	if a, ok := c.(interface{ GetTunnelAuth() *TunnelAuth }); ok {
		return a.GetTunnelAuth()
	}
	return nil
}

// VisitorKey is a separate, domain-separated secret: visitors never receive the
// registration key. Only the issuer and the registering client have that key.
func (a TunnelAuth) VisitorKey() string {
	mac := hmac.New(sha256.New, []byte(a.TunnelKey))
	mac.Write([]byte("frp/visitor/v1:" + a.TunnelID))
	return hex.EncodeToString(mac.Sum(nil))
}

// Matches checks server-assigned resources, not client-local settings. It is
// used both when saving a proxy and when registering it with frps.
func MatchesTunnel(m *msg.NewProxy, typ, domain, location, service string) bool {
	if m.Group != "" || m.GroupKey != "" || m.RemotePort != 0 || m.RouteByHTTPUser != "" || m.SubDomain != "" {
		return false
	}
	if domain != "" {
		if !slices.Equal(m.CustomDomains, []string{domain}) {
			return false
		}
	} else if len(m.CustomDomains) > 0 {
		return false
	}
	if location != "" {
		if !slices.Equal(m.Locations, []string{location}) {
			return false
		}
	} else if len(m.Locations) > 0 {
		return false
	}
	switch typ {
	case "tcp", "udp", "http", "https":
		return true
	case "tcpmux":
		return m.Multiplexer == "httpconnect"
	case "stcp", "sudp", "xtcp":
		return m.ProxyName == service && len(m.AllowUsers) == 0 && m.Sk == ""
	}
	return false
}
