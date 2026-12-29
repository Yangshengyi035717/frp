// Copyright 2026 The frp Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package server

import (
	"errors"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/msg"
	"github.com/fatedier/frp/pkg/naming"
	"github.com/fatedier/frp/server/tunnel"
)

// Resolution is advisory. Repeat it at registration while holding the resource lock.
func (ctl *Control) binding(cfg *v1.ServerConfig, protocol, id, key string) (tunnel.Binding, bool) {
	rc := ctl.sessionCtx.RC
	b, ok := rc.Tunnels.Lookup(id, key, protocol)
	if !ok || cfg == nil {
		return tunnel.Binding{}, false
	}
	if b.RemotePort != 0 {
		return b, len(cfg.AllowPorts) > 0 && rc.TCPPortManager.IsAllowed(b.RemotePort) && rc.UDPPortManager.IsAllowed(b.RemotePort)
	}
	return b, b.Domain == "" || b.EntryPort(cfg) > 0
}

func (ctl *Control) handleResolveTunnel(m msg.Message) {
	req := m.(*msg.ResolveTunnel)
	resp := &msg.ResolveTunnelResp{TransactionID: req.TransactionID}
	cfg, release := ctl.sessionCtx.RC.BeginPortRegistration()
	if b, ok := ctl.binding(cfg, req.ProxyType, req.TunnelID, req.TunnelKey); ok {
		resp.ProxyType = b.Type
		resp.RemotePort = b.RemotePort
		resp.AutoAssignPortsOnly = cfg.AutoAssignPortsOnly
		resp.Domain, resp.Path, resp.EntryPort = b.Domain, b.Path, b.EntryPort(cfg)
		resp.ServiceName = b.ServiceName
	}
	release()
	_ = ctl.msgDispatcher.Send(resp)
}

func (ctl *Control) authorizeTunnel(cfg *v1.ServerConfig, req *msg.NewProxy, proxy v1.ProxyConfigurer) error {
	store := ctl.sessionCtx.RC.Tunnels
	if req.TunnelID == "" && req.TunnelKey == "" && !store.Enabled() {
		return nil
	}
	typ := proxy.GetBaseConfig().Type
	if typ == "" {
		typ = "tcp"
	}
	b, ok := ctl.binding(cfg, typ, req.TunnelID, req.TunnelKey)
	if !ok || !v1.MatchesTunnel(req, b.Type, b.Domain, b.Path, naming.AddUserPrefix(ctl.sessionCtx.LoginMsg.User, b.ServiceName)) {
		return errors.New("tunnel authorization failed: check tunnel ID, key, protocol and port policy or route")
	}
	auth := v1.ProxyTunnel(proxy)
	if auth == nil {
		return errors.New("unsupported tunnel type")
	}
	auth.TunnelKey = ""
	visitorKey := func() string { return (v1.TunnelAuth{TunnelID: b.ID, TunnelKey: req.TunnelKey}).VisitorKey() }
	switch p := proxy.(type) {
	case *v1.TCPProxyConfig:
		p.RemotePort = b.RemotePort
	case *v1.UDPProxyConfig:
		p.RemotePort = b.RemotePort
	case *v1.STCPProxyConfig:
		p.Secretkey = visitorKey()
	case *v1.SUDPProxyConfig:
		p.Secretkey = visitorKey()
	case *v1.XTCPProxyConfig:
		p.Secretkey = visitorKey()
	}
	return nil
}

// Use the same listener snapshot that authorized the route. The numeric
// address is supplied by the port manager, not the registration request.
func assignedAddress(cfg *v1.ServerConfig, req *msg.NewProxy, fallback string) string {
	switch req.ProxyType {
	case "http", "https", "tcpmux":
		if len(req.CustomDomains) != 1 {
			return fallback
		}
		path := ""
		if len(req.Locations) == 1 {
			path = req.Locations[0]
		}
		port := (tunnel.Binding{Type: req.ProxyType}).EntryPort(cfg)
		return msg.TunnelAddress(req.ProxyType, req.CustomDomains[0], path, port)
	case "stcp", "sudp", "xtcp":
		return req.ProxyName
	}
	return fallback
}
