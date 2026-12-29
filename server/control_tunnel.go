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
)

// resolveTunnel is called with the registration lock held. Lookup is advisory:
// registration repeats the check in case a binding or range has since changed.
func (ctl *Control) resolveTunnel(cfg *v1.ServerConfig, protocol, id, key string) int {
	rc := ctl.sessionCtx.RC
	if cfg == nil || len(cfg.AllowPorts) == 0 || rc.Tunnels == nil || id == "" || key == "" {
		return 0
	}
	port, ok := rc.Tunnels.Resolve(id, key, protocol)
	if !ok || !rc.TCPPortManager.IsAllowed(port) || !rc.UDPPortManager.IsAllowed(port) {
		return 0
	}
	return port
}

func (ctl *Control) handleResolveTunnel(m msg.Message) {
	req := m.(*msg.ResolveTunnel)
	resp := &msg.ResolveTunnelResp{TransactionID: req.TransactionID}
	cfg, release := ctl.sessionCtx.RC.BeginPortRegistration()
	resp.RemotePort = ctl.resolveTunnel(cfg, req.ProxyType, req.TunnelID, req.TunnelKey)
	if resp.RemotePort != 0 {
		resp.AutoAssignPortsOnly = cfg.AutoAssignPortsOnly
	}
	release()
	_ = ctl.msgDispatcher.Send(resp)
}

func (ctl *Control) authorizeTunnel(cfg *v1.ServerConfig, req *msg.NewProxy, proxy v1.ProxyConfigurer) error {
	var remotePort *int
	switch p := proxy.(type) {
	case *v1.TCPProxyConfig:
		remotePort = &p.RemotePort
	case *v1.UDPProxyConfig:
		remotePort = &p.RemotePort
	default:
		return nil
	}
	store := ctl.sessionCtx.RC.Tunnels
	if req.TunnelID == "" && req.TunnelKey == "" && (store == nil || !store.Enabled()) {
		return nil // No bindings have ever been issued for this server.
	}
	port := ctl.resolveTunnel(cfg, req.ProxyType, req.TunnelID, req.TunnelKey)
	if port == 0 || *remotePort != 0 || req.Group != "" || req.GroupKey != "" {
		return errors.New("tunnel authorization failed: check tunnel ID, key, protocol and port policy")
	}
	// The server chooses the bound port after validating the original request
	// against autoAssignPortsOnly. The normal port manager enforces exclusivity.
	if tcp, ok := proxy.(*v1.TCPProxyConfig); ok {
		tcp.TunnelKey = ""
	} else if udp, ok := proxy.(*v1.UDPProxyConfig); ok {
		udp.TunnelKey = ""
	}
	*remotePort = port
	return nil
}
