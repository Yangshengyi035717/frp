// Copyright 2019 fatedier, fatedier@gmail.com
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

package controller

import (
	"slices"
	"sync"

	"github.com/fatedier/frp/pkg/config/types"
	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/nathole"
	plugin "github.com/fatedier/frp/pkg/plugin/server"
	netpkg "github.com/fatedier/frp/pkg/util/net"
	"github.com/fatedier/frp/pkg/util/tcpmux"
	"github.com/fatedier/frp/pkg/util/vhost"
	"github.com/fatedier/frp/server/group"
	"github.com/fatedier/frp/server/ports"
	"github.com/fatedier/frp/server/tunnel"
	"github.com/fatedier/frp/server/visitor"
)

// All resource managers and controllers
type ResourceController struct {
	// Manage all visitor listeners
	VisitorManager *visitor.Manager

	// TCP Group Controller
	TCPGroupCtl *group.TCPGroupCtl

	// HTTP Group Controller
	HTTPGroupCtl *group.HTTPGroupController

	// HTTPS Group Controller
	HTTPSGroupCtl *group.HTTPSGroupController

	// TCP Mux Group Controller
	TCPMuxGroupCtl *group.TCPMuxGroupCtl

	// Manage all TCP ports
	TCPPortManager *ports.Manager

	// Manage all UDP ports
	UDPPortManager *ports.Manager

	// Keep validation and allocation on the same policy throughout registration.
	portPolicyMu sync.RWMutex
	portConfig   *v1.ServerConfig
	Tunnels      *tunnel.Store

	// For HTTP proxies, forwarding HTTP requests
	HTTPReverseProxy *vhost.HTTPReverseProxy

	// For HTTPS proxies, route requests to different clients by hostname and other information
	VhostHTTPSMuxer *vhost.HTTPSMuxer

	// Controller for nat hole connections
	NatHoleController *nathole.Controller

	// TCPMux HTTP CONNECT multiplexer
	TCPMuxHTTPConnectMuxer *tcpmux.HTTPConnectTCPMuxer

	// All server manager plugin
	PluginManager *plugin.Manager

	// Shared coarse monotonic clock for streaming proxy traffic stats throttling
	StatsClock *netpkg.CoarseClock
}

func (rc *ResourceController) InitPortManagers(cfg *v1.ServerConfig) {
	rc.portConfig = cfg
	rc.TCPPortManager = ports.NewManager("tcp", cfg.ProxyBindAddr, cfg.AllowPorts)
	rc.UDPPortManager = ports.NewManager("udp", cfg.ProxyBindAddr, cfg.AllowPorts)
	rc.TCPGroupCtl = group.NewTCPGroupCtl(rc.TCPPortManager)
}

// BeginPortRegistration pins the immutable validation config and both port
// pools until the caller has finished installing the proxy.
func (rc *ResourceController) BeginPortRegistration() (*v1.ServerConfig, func()) {
	rc.portPolicyMu.RLock()
	return rc.portConfig, rc.portPolicyMu.RUnlock
}

// BeginTunnelChange prevents a registration or a port policy change from
// racing with a new binding or revocation.
func (rc *ResourceController) BeginTunnelChange() (*v1.ServerConfig, func()) {
	rc.portPolicyMu.Lock()
	return rc.portConfig, rc.portPolicyMu.Unlock
}

func (rc *ResourceController) CurrentPortPolicy() ([]types.PortsRange, bool) {
	rc.portPolicyMu.RLock()
	defer rc.portPolicyMu.RUnlock()
	return slices.Clone(rc.portConfig.AllowPorts), rc.portConfig.AutoAssignPortsOnly
}

// ApplyPortPolicy publishes a validated policy without mutating the startup
// config shared by existing sessions or replacing managers with live listeners.
func (rc *ResourceController) ApplyPortPolicy(allowed []types.PortsRange, autoOnly bool) {
	rc.portPolicyMu.Lock()
	defer rc.portPolicyMu.Unlock()

	next := *rc.portConfig
	next.AllowPorts = slices.Clone(allowed)
	next.AutoAssignPortsOnly = autoOnly
	rc.TCPPortManager.SetAllowedPorts(next.AllowPorts)
	rc.UDPPortManager.SetAllowedPorts(next.AllowPorts)
	rc.portConfig = &next
}

func (rc *ResourceController) Close() error {
	if rc.TCPPortManager != nil {
		rc.TCPPortManager.Close()
	}
	if rc.UDPPortManager != nil {
		rc.UDPPortManager.Close()
	}
	if rc.VhostHTTPSMuxer != nil {
		rc.VhostHTTPSMuxer.Close()
	}
	if rc.TCPMuxHTTPConnectMuxer != nil {
		rc.TCPMuxHTTPConnectMuxer.Close()
	}
	if rc.StatsClock != nil {
		rc.StatsClock.Stop()
	}
	return nil
}
