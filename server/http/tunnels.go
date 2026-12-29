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

package http

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/fatedier/frp/pkg/config/types"
	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/config/v1/validation"
	httppkg "github.com/fatedier/frp/pkg/util/http"
	"github.com/fatedier/frp/server/controller"
	"github.com/fatedier/frp/server/tunnel"
)

type tunnelView struct {
	tunnel.Binding
	Allowed      bool `json:"allowed"`
	PortConflict bool `json:"portConflict,omitempty"`
}

type tunnelList struct {
	Enabled             bool         `json:"enabled"`
	Editable            bool         `json:"editable"`
	AllowPortsStr       string       `json:"allowPortsStr"`
	AutoAssignPortsOnly bool         `json:"autoAssignPortsOnly"`
	Tunnels             []tunnelView `json:"tunnels"`
}

type issuedTunnel struct {
	tunnel.Binding
	Key string `json:"key"`
}

// NewTunnelHandler serves authenticated dashboard routes. Only creation returns a key.
func NewTunnelHandler(cfg *v1.ServerConfig, rc *controller.ResourceController, store *tunnel.Store) httppkg.APIHandler {
	editable := func() bool {
		return cfg.WebServer.Password != "" && cfg.WebServer.AssetsDir == "" && store.Editable()
	}
	return func(ctx *httppkg.Context) (any, error) {
		ctx.Resp.Header().Set("Cache-Control", "no-store")
		if ctx.Req.Method == http.MethodGet {
			active, release := rc.BeginPortRegistration()
			defer release()
			list := tunnelList{
				Enabled:             store.Enabled(),
				Editable:            editable(),
				AllowPortsStr:       types.PortsRangeSlice(active.AllowPorts).String(),
				AutoAssignPortsOnly: active.AutoAssignPortsOnly,
				Tunnels:             []tunnelView{},
			}
			for _, binding := range store.List() {
				allowed := len(active.AllowPorts) > 0 && rc.TCPPortManager.IsAllowed(binding.RemotePort) && rc.UDPPortManager.IsAllowed(binding.RemotePort) && !reservedPort(active, binding.RemotePort)
				list.Tunnels = append(list.Tunnels, tunnelView{
					Binding:      binding,
					Allowed:      allowed,
					PortConflict: allowed && (!rc.TCPPortManager.IsAvailable(binding.RemotePort) || !rc.UDPPortManager.IsAvailable(binding.RemotePort)),
				})
			}
			return list, nil
		}
		if !editable() || ctx.Req.Header.Get("X-Frp-Dashboard") != "1" {
			return nil, httppkg.NewError(http.StatusForbidden, "tunnel management is read-only")
		}
		if ctx.Req.Method == http.MethodDelete {
			_, release := rc.BeginTunnelChange()
			defer release()
			id := ctx.Param("id")
			found := false
			for _, b := range store.List() {
				if b.ID == id {
					found = true
					break
				}
			}
			if !found {
				return nil, tunnelStoreError(tunnel.ErrConflict)
			}
			if err := store.Revoke(id); err != nil {
				return nil, tunnelStoreError(err)
			}
			return struct{}{}, nil
		}
		if ctx.Req.Method != http.MethodPost {
			return nil, httppkg.NewError(http.StatusMethodNotAllowed, "unsupported tunnel operation")
		}
		var change struct {
			Type       string `json:"type"`
			RemotePort *int   `json:"remotePort"`
		}
		media, _, _ := mime.ParseMediaType(ctx.Req.Header.Get("Content-Type"))
		decoder := json.NewDecoder(http.MaxBytesReader(ctx.Resp, ctx.Req.Body, 16<<10))
		decoder.DisallowUnknownFields()
		if media != "application/json" || decoder.Decode(&change) != nil || decoder.Decode(new(any)) != io.EOF ||
			(change.Type != "tcp" && change.Type != "udp") || change.RemotePort == nil || *change.RemotePort < 0 || *change.RemotePort > 65535 {
			return nil, httppkg.NewError(http.StatusBadRequest, "invalid tunnel request")
		}

		// Keep the policy and binding set stable until the new binding is durable.
		// Issuing does not reserve the runtime port; registration still validates
		// the latest pool when a client connects.
		active, release := rc.BeginTunnelChange()
		defer release()
		port, err := selectTunnelPort(active, rc, store, *change.RemotePort)
		if err != nil {
			return nil, err
		}
		binding, key, err := store.Create(change.Type, port)
		if err != nil {
			return nil, tunnelStoreError(err)
		}
		return issuedTunnel{Binding: binding, Key: key}, nil
	}
}

func reservedPort(cfg *v1.ServerConfig, port int) bool {
	switch port {
	case cfg.BindPort, cfg.KCPBindPort, cfg.QUICBindPort, cfg.WebServer.Port, cfg.MetricsServer.Port,
		cfg.VhostHTTPPort, cfg.VhostHTTPSPort, cfg.TCPMuxHTTPConnectPort, cfg.SSHTunnelGateway.BindPort:
		return true
	}
	return false
}

func selectTunnelPort(cfg *v1.ServerConfig, rc *controller.ResourceController, store *tunnel.Store, requested int) (int, error) {
	// Never interpret an empty pool as permission to issue arbitrary ports.
	allowPorts := cfg.AllowPorts
	if validation.ValidateServerPortPolicy(&v1.ServerConfig{AllowPorts: allowPorts, AutoAssignPortsOnly: true}) != nil ||
		(requested != 0 && !rc.TCPPortManager.IsAllowed(requested)) {
		return 0, httppkg.NewError(http.StatusBadRequest, "a port within the configured ranges is required")
	}
	var assigned [65536]bool
	for _, b := range store.List() {
		assigned[b.RemotePort] = true
	}
	available := func(port int) bool {
		return !assigned[port] && !reservedPort(cfg, port) && rc.TCPPortManager.IsAvailable(port) && rc.UDPPortManager.IsAvailable(port)
	}
	if requested != 0 {
		if available(requested) {
			return requested, nil
		}
	} else {
		for _, r := range allowPorts {
			lo, hi := r.Start, r.End
			if r.Single != 0 {
				lo, hi = r.Single, r.Single
			}
			for port := lo; port <= hi; port++ {
				if available(port) {
					return port, nil
				}
			}
		}
	}
	return 0, httppkg.NewError(http.StatusConflict, "no available tunnel port")
}

func tunnelStoreError(err error) error {
	if errors.Is(err, tunnel.ErrConflict) {
		return httppkg.NewError(http.StatusConflict, "tunnel bindings changed or port already assigned")
	}
	return httppkg.NewError(http.StatusInternalServerError, "could not save tunnel bindings")
}
