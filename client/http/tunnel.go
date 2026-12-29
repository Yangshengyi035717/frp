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
	nethttp "net/http"

	v1 "github.com/fatedier/frp/pkg/config/v1"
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

type tunnelLookupResponse struct {
	RemotePort          int  `json:"remotePort"`
	AutoAssignPortsOnly bool `json:"autoAssignPortsOnly"`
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
