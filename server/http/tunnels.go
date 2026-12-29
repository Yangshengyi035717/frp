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
	"slices"
	"strings"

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
	Active       bool `json:"active"`
	PortConflict bool `json:"portConflict,omitempty"`
}

type tunnelList struct {
	DisabledTypes       []string       `json:"disabledTypes,omitempty"`
	EntryPorts          map[string]int `json:"entryPorts"`
	Enabled             bool           `json:"enabled"`
	Editable            bool           `json:"editable"`
	AllowPortsStr       string         `json:"allowPortsStr"`
	AutoAssignPortsOnly bool           `json:"autoAssignPortsOnly"`
	Tunnels             []tunnelView   `json:"tunnels"`
}

type issuedTunnel struct {
	tunnel.Binding
	Key        string `json:"key"`
	VisitorKey string `json:"visitorKey,omitempty"`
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
				DisabledTypes: store.DisabledTypes(),
				EntryPorts: map[string]int{
					"http": active.VhostHTTPPort, "https": active.VhostHTTPSPort,
					"tcpmux": active.TCPMuxHTTPConnectPort,
				},
				Enabled:             store.Enabled(),
				Editable:            editable(),
				AllowPortsStr:       types.PortsRangeSlice(active.AllowPorts).String(),
				AutoAssignPortsOnly: active.AutoAssignPortsOnly,
				Tunnels:             []tunnelView{},
			}
			for _, binding := range store.List() {
				list.Tunnels = append(list.Tunnels, describeTunnel(active, rc, binding))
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
			if err := store.Revoke(id); err != nil {
				return nil, tunnelStoreError(err)
			}
			return struct{}{}, nil
		}
		if ctx.Req.Method != http.MethodPost && ctx.Req.Method != http.MethodPut {
			return nil, httppkg.NewError(http.StatusMethodNotAllowed, "unsupported tunnel operation")
		}
		media, _, _ := mime.ParseMediaType(ctx.Req.Header.Get("Content-Type"))
		decoder := json.NewDecoder(http.MaxBytesReader(ctx.Resp, ctx.Req.Body, 16<<10))
		decoder.DisallowUnknownFields()
		invalid := httppkg.NewError(http.StatusBadRequest, "invalid tunnel request")
		if media != "application/json" {
			return nil, invalid
		}
		active, release := rc.BeginTunnelChange()
		defer release()
		id := ctx.Param("id")
		if ctx.Req.Method == http.MethodPut && id == "" {
			var policy struct {
				DisabledTypes []string `json:"disabledTypes"`
			}
			if decoder.Decode(&policy) != nil || decoder.Decode(new(any)) != io.EOF || policy.DisabledTypes == nil {
				return nil, invalid
			}
			if err := store.SetDisabledTypes(policy.DisabledTypes); err != nil {
				return nil, tunnelStoreError(err)
			}
			return struct{}{}, nil
		}
		var change struct {
			Type        string `json:"type"`
			RemotePort  *int   `json:"remotePort"`
			Domain      string `json:"domain"`
			Path        string `json:"path"`
			ServiceName string `json:"serviceName"`
			Disabled    bool   `json:"disabled"`
		}
		if decoder.Decode(&change) != nil || decoder.Decode(new(any)) != io.EOF {
			return nil, invalid
		}
		b := tunnel.Binding{
			ID: id, Type: change.Type, Disabled: change.Disabled,
			Domain: strings.TrimSuffix(strings.ToLower(strings.TrimSpace(change.Domain)), "."),
			Path:   strings.TrimSpace(change.Path), ServiceName: strings.TrimSpace(change.ServiceName),
		}
		if change.RemotePort != nil {
			b.RemotePort = *change.RemotePort
		}
		if b.Type == "http" && b.Path == "" {
			b.Path = "/"
		}
		var existing tunnel.Binding
		if id != "" {
			for _, entry := range store.List() {
				if entry.ID == id {
					existing = entry
					break
				}
			}
			if existing.ID == "" || existing.Type != b.Type {
				return nil, tunnelStoreError(tunnel.ErrConflict)
			}
		}
		if b.Type == "tcp" || b.Type == "udp" {
			if change.RemotePort == nil || b.RemotePort < 0 || b.RemotePort > 65535 {
				return nil, invalid
			}
			if id == "" || b.RemotePort != existing.RemotePort {
				if id != "" && describeTunnel(active, rc, existing).Active {
					return nil, tunnelStoreError(tunnel.ErrConflict)
				}
				port, err := selectTunnelPort(active, rc, store, b.RemotePort)
				if err != nil {
					return nil, err
				}
				b.RemotePort = port
			}
		}
		if !b.Valid() {
			return nil, invalid
		}
		if !b.Disabled && (slices.Contains(store.DisabledTypes(), b.Type) || b.Domain != "" && b.EntryPort(active) == 0) {
			return nil, httppkg.NewError(http.StatusBadRequest, "protocol listener disabled")
		}
		suffix := strings.TrimSuffix(strings.ToLower(active.SubDomainHost), ".")
		if b.Domain != "" && suffix != "" && strings.HasSuffix(b.Domain, "."+suffix) {
			return nil, invalid
		}
		if id != "" {
			if err := store.Update(b); err != nil {
				return nil, tunnelStoreError(err)
			}
			return b, nil
		}
		if b.Disabled {
			return nil, invalid
		}
		binding, key, err := store.Issue(b)
		if err != nil {
			return nil, tunnelStoreError(err)
		}
		issued := issuedTunnel{Binding: binding, Key: key}
		if b.ServiceName != "" {
			issued.VisitorKey = (v1.TunnelAuth{TunnelID: binding.ID, TunnelKey: key}).VisitorKey()
		}
		return issued, nil
	}
}

// Listing is read-only: do not bind sockets while clients may be registering.
// A running proxy can remain active even after a policy change excludes it.
func describeTunnel(cfg *v1.ServerConfig, rc *controller.ResourceController, binding tunnel.Binding) tunnelView {
	enabled := !binding.Disabled && !slices.Contains(rc.Tunnels.DisabledTypes(), binding.Type)
	if binding.RemotePort == 0 {
		return tunnelView{
			Binding: binding,
			Allowed: enabled && (binding.Domain == "" || binding.EntryPort(cfg) > 0),
			Active:  rc.Tunnels.Active(binding.ID),
		}
	}
	manager, other := rc.TCPPortManager, rc.UDPPortManager
	if binding.Type == "udp" {
		manager, other = other, manager
	}
	port := binding.RemotePort
	allowed := len(cfg.AllowPorts) > 0 && !reservedPort(cfg, port) && manager.IsAllowed(port) && other.IsAllowed(port)
	owner, claimed := manager.TunnelOwner(port)
	_, otherClaimed := other.TunnelOwner(port)
	active := claimed && owner == binding.ID
	return tunnelView{
		Binding:      binding,
		Allowed:      allowed && enabled,
		Active:       active,
		PortConflict: allowed && (otherClaimed || (claimed && !active)),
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
	var skip [65536]bool
	for _, b := range store.List() {
		skip[b.RemotePort] = true
	}
	available := func(port int) bool {
		if skip[port] || reservedPort(cfg, port) {
			return false
		}
		// Numeric ports are exclusive across protocols. Probe each candidate
		// at most once even if the configured ranges overlap.
		skip[port] = true
		return rc.TCPPortManager.CanBind(port) && rc.UDPPortManager.CanBind(port)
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
	if errors.Is(err, tunnel.ErrInvalidPolicy) {
		return httppkg.NewError(http.StatusBadRequest, "invalid tunnel protocol policy")
	}
	if errors.Is(err, tunnel.ErrConflict) {
		return httppkg.NewError(http.StatusConflict, "tunnel bindings changed or port already assigned")
	}
	return httppkg.NewError(http.StatusInternalServerError, "could not save tunnel bindings")
}
