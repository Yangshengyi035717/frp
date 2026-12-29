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
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/pkg/config/types"
	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/msg"
	"github.com/fatedier/frp/server/tunnel"
)

func newTunnelTestControl(t *testing.T, cfgFrag string) (*Service, *Control) {
	t.Helper()
	svr, _, _ := newLifecycleTestService(t, false)
	t.Cleanup(func() { _ = svr.Close() })
	ctl, _, _, _ := newYamuxTestControl(t, svr)
	if cfgFrag == "" {
		return svr, ctl
	}
	tunnels, err := tunnel.Open(filepath.Join(t.TempDir(), cfgFrag))
	require.NoError(t, err)
	svr.rc.Tunnels = tunnels
	return svr, ctl
}

func TestTunnelAuthorizationLifecycle(t *testing.T) {
	port := freeLifecycleTCPPort(t)
	svr, ctl := newTunnelTestControl(t, "frps.toml")
	pool := []types.PortsRange{{Single: port}}
	svr.rc.ApplyPortPolicy(pool, false)
	binding, key, err := svr.rc.Tunnels.Create("tcp", port)
	require.NoError(t, err)

	// Once a binding exists, missing or mismatched credentials never reach a port manager.
	for _, req := range []*msg.NewProxy{
		{ProxyName: "missing", RemotePort: port},
		{ProxyName: "wrong-type", ProxyType: "udp", TunnelID: binding.ID, TunnelKey: key},
		{ProxyName: "wrong-key", TunnelID: binding.ID, TunnelKey: "bad"},
		{ProxyName: "explicit-bound-port", TunnelID: binding.ID, TunnelKey: key, RemotePort: port},
		{ProxyName: "wrong-port", TunnelID: binding.ID, TunnelKey: key, RemotePort: port + 1},
		{ProxyName: "wrong-group", TunnelID: binding.ID, TunnelKey: key, Group: "group"},
		{ProxyName: "wrong-group-key", TunnelID: binding.ID, TunnelKey: key, GroupKey: "key"},
	} {
		_, err := ctl.RegisterProxy(req)
		require.ErrorContains(t, err, "tunnel authorization failed", req.ProxyName)
	}

	addr, err := ctl.RegisterProxy(&msg.NewProxy{ProxyName: "bound", TunnelID: binding.ID, TunnelKey: key})
	require.NoError(t, err)
	require.Equal(t, ":"+itoa(port), addr)
	bounded, ok := ctl.sessionCtx.PxyManager.GetByName("bound")
	require.True(t, ok)
	require.Empty(t, bounded.GetConfigurer().(*v1.TCPProxyConfig).TunnelKey)
	owner, claimed := svr.rc.TCPPortManager.TunnelOwner(port)
	require.True(t, claimed)
	require.Equal(t, binding.ID, owner)
	// The same binding cannot be registered under another name while its port is held.
	_, err = ctl.RegisterProxy(&msg.NewProxy{ProxyName: "duplicate", TunnelID: binding.ID, TunnelKey: key})
	require.ErrorContains(t, err, "port already used")

	// Revocation affects new registrations only; the existing proxy keeps its port.
	require.NoError(t, svr.rc.Tunnels.Revoke(binding.ID))
	_, err = ctl.RegisterProxy(&msg.NewProxy{ProxyName: "revoked", TunnelID: binding.ID, TunnelKey: key})
	require.ErrorContains(t, err, "tunnel authorization failed")
	// Even after every binding is removed, unauthenticated legacy mode stays closed.
	_, err = ctl.RegisterProxy(&msg.NewProxy{ProxyName: "legacy-after-enable", RemotePort: port})
	require.ErrorContains(t, err, "tunnel authorization failed")
	assertLifecyclePorts(t, []string{"127.0.0.1:" + itoa(port)}, false)

	// Live range removal closes new registrations without closing the existing proxy.
	svr.rc.ApplyPortPolicy([]types.PortsRange{{Single: port + 100}}, false)
	require.NoError(t, ctl.CloseProxy(&msg.CloseProxy{ProxyName: "bound"}))
	_, claimed = svr.rc.TCPPortManager.TunnelOwner(port)
	require.False(t, claimed)
	assertLifecyclePorts(t, []string{"127.0.0.1:" + itoa(port)}, true)
}

func TestTunnelAuthorizationAutoOnlyAndLegacyMode(t *testing.T) {
	port := freeQUICUDPPort(t)
	svr, ctl := newTunnelTestControl(t, "frps.toml")
	svr.rc.ApplyPortPolicy([]types.PortsRange{{Single: port}}, true)

	// Before the first binding is issued, legacy clients remain compatible.
	addr, err := ctl.RegisterProxy(&msg.NewProxy{ProxyName: "legacy", ProxyType: "udp"})
	require.NoError(t, err)
	require.Equal(t, ":"+itoa(port), addr)
	require.NoError(t, ctl.CloseProxy(&msg.CloseProxy{ProxyName: "legacy"}))

	binding, key, err := svr.rc.Tunnels.Create("udp", port)
	require.NoError(t, err)
	// Under auto-only, remotePort=0 is validated before the bound port is applied.
	_, err = ctl.RegisterProxy(&msg.NewProxy{ProxyName: "explicit", ProxyType: "udp", TunnelID: binding.ID, TunnelKey: key, RemotePort: port})
	require.ErrorContains(t, err, "requires automatic port assignment")
	_, err = ctl.RegisterProxy(&msg.NewProxy{ProxyName: "missing", ProxyType: "udp"})
	require.ErrorContains(t, err, "tunnel authorization failed")
	addr, err = ctl.RegisterProxy(&msg.NewProxy{ProxyName: "bound", ProxyType: "udp", TunnelID: binding.ID, TunnelKey: key})
	require.NoError(t, err)
	require.Equal(t, ":"+itoa(port), addr)
	owner, claimed := svr.rc.UDPPortManager.TunnelOwner(port)
	require.True(t, claimed)
	require.Equal(t, binding.ID, owner)
	require.NoError(t, ctl.CloseProxy(&msg.CloseProxy{ProxyName: "bound"}))
	_, claimed = svr.rc.UDPPortManager.TunnelOwner(port)
	require.False(t, claimed)
}

func itoa(n int) string {
	return fmt.Sprint(n)
}

func TestTunnelRouteAuthorization(t *testing.T) {
	svr, ctl := newTunnelTestControl(t, "frps.toml")
	cfg := &v1.ServerConfig{VhostHTTPPort: 8080, VhostHTTPSPort: 443, TCPMuxHTTPConnectPort: 3128}
	for _, tc := range []struct {
		b    tunnel.Binding
		addr string
	}{
		{tunnel.Binding{Type: "http", Domain: "dash.example", Path: "/app"}, "http://dash.example:8080/app"},
		{tunnel.Binding{Type: "https", Domain: "dash.example"}, "https://dash.example"},
		{tunnel.Binding{Type: "tcpmux", Domain: "dev.example"}, "dev.example:3128"},
		{tunnel.Binding{Type: "stcp", ServiceName: "test1"}, "test1"},
		{tunnel.Binding{Type: "sudp", ServiceName: "test2"}, "test2"},
		{tunnel.Binding{Type: "xtcp", ServiceName: "test3"}, "test3"},
	} {
		b, key, err := svr.rc.Tunnels.Issue(tc.b)
		require.NoError(t, err)
		req := msg.NewProxy{ProxyType: b.Type, TunnelID: b.ID, TunnelKey: key, ProxyName: "site"}
		if b.Domain != "" {
			req.CustomDomains = []string{b.Domain}
		} else {
			req.ProxyName = b.ServiceName
		}
		if b.Path != "" {
			req.Locations = []string{b.Path}
		}
		if b.Type == "tcpmux" {
			req.Multiplexer = "httpconnect"
		}
		check := func(m msg.NewProxy) error {
			p := v1.NewProxyConfigurerByType(v1.ProxyType(b.Type))
			p.UnmarshalFromMsg(&m)
			err := ctl.authorizeTunnel(cfg, &m, p)
			if err == nil {
				require.Empty(t, v1.ProxyTunnel(p).TunnelKey)
			}
			return err
		}
		require.NoError(t, check(req))
		require.Equal(t, tc.addr, assignedAddress(cfg, &req, ""))
		bad := req
		bad.CustomDomains = []string{"other.example"}
		require.Error(t, check(bad))
		bad = req
		bad.TunnelKey = ""
		require.Error(t, check(bad))
		bad = req
		bad.Locations = []string{"/not-authorized"}
		require.Error(t, check(bad))
		if b.ServiceName != "" {
			bad = req
			bad.ProxyName = "different"
			require.Error(t, check(bad))
		}
	}
}
