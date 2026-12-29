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
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	nethttp "net/http"
	"strconv"
	"strings"

	"github.com/fatedier/frp/client/http/model"
	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/msg"
	httppkg "github.com/fatedier/frp/pkg/util/http"
)

// TunnelResolver asks the connected frps for the port bound to a credential.
type TunnelResolver func(context.Context, string, string, string) (int, bool, error)

var ErrTunnelRejected = errors.New("tunnel ID, key or protocol was rejected by frps")

type tunnelLookupRequest struct {
	Type      string `json:"type"`
	TunnelID  string `json:"tunnelID"`
	TunnelKey string `json:"tunnelKey"`
}

type BindingResolver func(context.Context, string, string, string) (*msg.ResolveTunnelResp, error)

type tunnelLookupResponse struct {
	Type                string `json:"type,omitempty"`
	Domain              string `json:"domain,omitempty"`
	Path                string `json:"path,omitempty"`
	ServiceName         string `json:"serviceName,omitempty"`
	EntryPort           int    `json:"entryPort,omitempty"`
	Address             string `json:"address,omitempty"`
	RemotePort          int    `json:"remotePort"`
	AutoAssignPortsOnly bool   `json:"autoAssignPortsOnly"`
}

// ResolveTunnel handles POST /api/tunnel/resolve. It never logs or caches the
// request body; the credential is verified against the connected frps.
func (c *Controller) ResolveTunnel(ctx *httppkg.Context) (any, error) {
	ctx.Resp.Header().Set("Cache-Control", "no-store")
	origin := nethttp.CrossOriginProtection{}
	check := &nethttp.Request{Method: nethttp.MethodPost, Host: ctx.Req.Host, Header: ctx.Req.Header}
	if ctx.Req.Header.Get("X-Frp-Dashboard") != "1" || origin.Check(check) != nil {
		return nil, httppkg.NewError(nethttp.StatusForbidden, "tunnel lookup is not allowed from this origin")
	}
	media, _, _ := mime.ParseMediaType(ctx.Req.Header.Get("Content-Type"))
	var req tunnelLookupRequest
	decoder := json.NewDecoder(nethttp.MaxBytesReader(ctx.Resp, ctx.Req.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if media != "application/json" || decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF {
		return nil, httppkg.NewError(nethttp.StatusBadRequest, "invalid tunnel lookup request")
	}
	return c.lookupTunnel(ctx.Req.Context(), req.Type, req.TunnelID, req.TunnelKey)
}

func (c *Controller) lookupTunnel(ctx context.Context, protocol, id, key string) (*tunnelLookupResponse, error) {
	if c.bindingResolver != nil {
		if !v1.ValidTunnelCredentials(id, key) || protocol != "" && !model.IsProxyType(protocol) {
			return nil, httppkg.NewError(400, "invalid tunnel credentials or protocol")
		}
		r, err := c.bindingResolver(ctx, protocol, id, key)
		if errors.Is(err, ErrTunnelRejected) {
			return nil, httppkg.NewError(403, ErrTunnelRejected.Error())
		}
		if err != nil || r == nil {
			return nil, httppkg.NewError(503, "tunnel lookup unavailable")
		}
		if protocol != "" && protocol != r.ProxyType {
			return nil, httppkg.NewError(403, ErrTunnelRejected.Error())
		}
		return c.describeBinding(r)
	}
	if protocol != "tcp" && protocol != "udp" || !v1.ValidTunnelCredentials(id, key) {
		return nil, httppkg.NewError(nethttp.StatusBadRequest, "invalid tunnel ID, key or protocol")
	}
	if c.tunnelResolver == nil {
		return nil, httppkg.NewError(nethttp.StatusServiceUnavailable, "tunnel lookup is unavailable")
	}
	port, autoOnly, err := c.tunnelResolver(ctx, protocol, id, key)
	if err != nil {
		if errors.Is(err, ErrTunnelRejected) {
			return nil, httppkg.NewError(nethttp.StatusForbidden, err.Error())
		}
		return nil, httppkg.NewError(nethttp.StatusServiceUnavailable, "could not query frps; check the connection and version")
	}
	if port < 1 || port > 65535 {
		return nil, httppkg.NewError(nethttp.StatusServiceUnavailable, "frps returned an invalid port")
	}
	return &tunnelLookupResponse{RemotePort: port, AutoAssignPortsOnly: autoOnly}, nil
}

func (c *Controller) describeBinding(r *msg.ResolveTunnelResp) (*tunnelLookupResponse, error) {
	invalid := httppkg.NewError(503, "invalid binding from frps")
	out := &tunnelLookupResponse{
		Type: r.ProxyType, Domain: r.Domain, Path: r.Path,
		EntryPort: r.EntryPort, ServiceName: r.ServiceName, RemotePort: r.RemotePort,
		AutoAssignPortsOnly: r.AutoAssignPortsOnly,
	}
	switch r.ProxyType {
	case "tcp", "udp":
		if r.RemotePort < 1 || r.RemotePort > 65535 {
			return nil, invalid
		}
		out.Address = c.portAddress(strconv.Itoa(r.RemotePort))
	case "http", "https", "tcpmux":
		if r.Domain == "" || r.EntryPort < 1 || r.EntryPort > 65535 {
			return nil, invalid
		}
		out.Address = msg.TunnelAddress(r.ProxyType, r.Domain, r.Path, r.EntryPort)
	case "stcp", "sudp", "xtcp":
		if r.ServiceName == "" {
			return nil, invalid
		}
		out.Address = r.ServiceName
	default:
		return nil, invalid
	}
	return out, nil
}

func (c *Controller) portAddress(port string) string {
	host := c.serverAddr
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return net.JoinHostPort(strings.Trim(host, "[]"), port)
}

func (c *Controller) verifyTunnel(ctx context.Context, cfg v1.ProxyConfigurer) error {
	auth := v1.ProxyTunnel(cfg)
	if auth == nil {
		return httppkg.NewError(400, "missing tunnel credentials")
	}
	typ := cfg.GetBaseConfig().Type
	route, err := c.lookupTunnel(ctx, typ, auth.TunnelID, auth.TunnelKey)
	if err != nil {
		return err
	}
	var wire msg.NewProxy
	cfg.MarshalToMsg(&wire)
	if !v1.MatchesTunnel(&wire, typ, route.Domain, route.Path, route.ServiceName) {
		return httppkg.NewError(400, "proxy does not match the assigned tunnel")
	}
	return nil
}
