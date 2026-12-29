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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/msg"
	httppkg "github.com/fatedier/frp/pkg/util/http"
)

const (
	testTunnelLookupID  = "0123456789abcdef0123456789abcdef"
	testTunnelLookupKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

func resolveTunnelRequest(t *testing.T, controller *Controller, body, contentType, origin string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/api/tunnel/resolve", strings.NewReader(body))
	r.Host = "127.0.0.1:7400"
	r.Header.Set("X-Frp-Dashboard", "1")
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	httppkg.MakeHTTPHandlerFunc(controller.ResolveTunnel)(w, r)
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	require.NotContains(t, w.Body.String(), testTunnelLookupKey)
	return w
}

func TestResolveTunnelSuccessAndRequestBoundary(t *testing.T) {
	var gotType, gotID, gotKey string
	called := 0
	c := NewController(ControllerParams{
		TunnelResolver: func(_ context.Context, typ, id, key string) (int, bool, error) {
			called++
			gotType, gotID, gotKey = typ, id, key
			return 7123, true, nil
		},
	})
	body := `{"type":"udp","tunnelID":"` + testTunnelLookupID + `","tunnelKey":"` + testTunnelLookupKey + `"}`
	w := resolveTunnelRequest(t, c, body, "application/json; charset=utf-8", "http://127.0.0.1:7400")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, 1, called)
	require.Equal(t, "udp", gotType)
	require.Equal(t, testTunnelLookupID, gotID)
	require.Equal(t, testTunnelLookupKey, gotKey)
	var resp tunnelLookupResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, tunnelLookupResponse{RemotePort: 7123, AutoAssignPortsOnly: true}, resp)
}

func TestResolveTunnelRejectsUntrustedRequestsBeforeLookup(t *testing.T) {
	valid := `{"type":"tcp","tunnelID":"` + testTunnelLookupID + `","tunnelKey":"` + testTunnelLookupKey + `"}`
	for _, tc := range []struct {
		name, body, contentType, origin, marker string
		want                                    int
	}{
		{"cross origin", valid, "application/json", "https://evil.example", "1", http.StatusForbidden},
		{"missing marker", valid, "application/json", "", "", http.StatusForbidden},
		{"wrong media", valid, "text/plain", "", "1", http.StatusBadRequest},
		{"unknown field", strings.Replace(valid, `}`, `,"extra":true}`, 1), "application/json", "", "1", http.StatusBadRequest},
		{"trailing json", valid + ` {}`, "application/json", "", "1", http.StatusBadRequest},
		{"uppercase hex", strings.Replace(valid, testTunnelLookupID, strings.ToUpper(testTunnelLookupID), 1), "application/json", "", "1", http.StatusBadRequest},
		{"short id", strings.Replace(valid, testTunnelLookupID, "abcd", 1), "application/json", "", "1", http.StatusBadRequest},
		{"short key", strings.Replace(valid, testTunnelLookupKey, "abcd", 1), "application/json", "", "1", http.StatusBadRequest},
		{"unsupported type", strings.Replace(valid, `"tcp"`, `"http"`, 1), "application/json", "", "1", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			c := NewController(ControllerParams{
				TunnelResolver: func(context.Context, string, string, string) (int, bool, error) {
					called = true
					return 7000, false, nil
				},
			})
			r := httptest.NewRequest(http.MethodPost, "/api/tunnel/resolve", strings.NewReader(tc.body))
			r.Host = "127.0.0.1:7400"
			r.Header.Set("Content-Type", tc.contentType)
			if tc.marker != "" {
				r.Header.Set("X-Frp-Dashboard", tc.marker)
			}
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			w := httptest.NewRecorder()
			httppkg.MakeHTTPHandlerFunc(c.ResolveTunnel)(w, r)
			require.Equal(t, tc.want, w.Code, w.Body.String())
			require.False(t, called)
			require.NotContains(t, w.Body.String(), testTunnelLookupKey)
		})
	}
}

func TestDashboardCreateRechecksTunnelBeforeSaving(t *testing.T) {
	for _, protocol := range []string{"tcp", "udp"} {
		t.Run(protocol, func(t *testing.T) {
			var saved, revoked bool
			c := NewController(ControllerParams{
				Manager: &fakeConfigManager{createStoreProxyFn: func(cfg v1.ProxyConfigurer) (v1.ProxyConfigurer, error) {
					saved = true
					return cfg, nil
				}},
				TunnelResolver: func(_ context.Context, typ, id, key string) (int, bool, error) {
					require.Equal(t, protocol, typ)
					require.Equal(t, testTunnelLookupID, id)
					require.Equal(t, testTunnelLookupKey, key)
					if revoked {
						return 0, false, ErrTunnelRejected
					}
					return 7123, false, nil
				},
			})
			create := func(auth v1.TunnelAuth) error {
				body, err := json.Marshal(map[string]any{"name": "web", "type": protocol, protocol: auth})
				require.NoError(t, err)
				req := httptest.NewRequest(http.MethodPost, "/api/store/proxies", strings.NewReader(string(body)))
				req.Header.Set("X-Frp-Dashboard", "1")
				_, err = c.CreateStoreProxy(httppkg.NewContext(httptest.NewRecorder(), req))
				return err
			}
			assertHTTPCode(t, create(v1.TunnelAuth{}), http.StatusBadRequest)
			require.False(t, saved)
			auth := v1.TunnelAuth{TunnelID: testTunnelLookupID, TunnelKey: testTunnelLookupKey}
			revoked = true
			assertHTTPCode(t, create(auth), http.StatusForbidden)
			require.False(t, saved)
			revoked = false
			require.NoError(t, create(auth))
			require.True(t, saved)
		})
	}
}

func TestResolveTunnelErrorMapping(t *testing.T) {
	valid := `{"type":"tcp","tunnelID":"` + testTunnelLookupID + `","tunnelKey":"` + testTunnelLookupKey + `"}`
	for _, tc := range []struct {
		name    string
		resolve TunnelResolver
		want    int
	}{
		{"unavailable", nil, http.StatusServiceUnavailable},
		{"rejected", func(context.Context, string, string, string) (int, bool, error) {
			return 0, false, ErrTunnelRejected
		}, http.StatusForbidden},
		{"transport error", func(context.Context, string, string, string) (int, bool, error) {
			return 0, false, errors.New("secret internal transport detail")
		}, http.StatusServiceUnavailable},
		{"invalid low port", func(context.Context, string, string, string) (int, bool, error) {
			return 0, false, nil
		}, http.StatusServiceUnavailable},
		{"invalid high port", func(context.Context, string, string, string) (int, bool, error) {
			return 65536, false, nil
		}, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewController(ControllerParams{TunnelResolver: tc.resolve})
			w := resolveTunnelRequest(t, c, valid, "application/json", "")
			require.Equal(t, tc.want, w.Code, w.Body.String())
			require.NotContains(t, w.Body.String(), "secret internal")
		})
	}
}

func TestTunnelDiscoveryAddresses(t *testing.T) {
	for _, tc := range []struct {
		host    string
		binding msg.ResolveTunnelResp
		want    string
	}{
		{"::1", msg.ResolveTunnelResp{ProxyType: "tcp", RemotePort: 7012}, "[::1]:7012"},
		{"[::1]:7000", msg.ResolveTunnelResp{ProxyType: "udp", RemotePort: 7013}, "[::1]:7013"},
		{"frps.example", msg.ResolveTunnelResp{ProxyType: "http", Domain: "site.example", Path: "/app", EntryPort: 80}, "http://site.example/app"},
		{"frps.example", msg.ResolveTunnelResp{ProxyType: "https", Domain: "site.example", EntryPort: 8443}, "https://site.example:8443"},
		{"frps.example", msg.ResolveTunnelResp{ProxyType: "tcpmux", Domain: "site.example", EntryPort: 8123}, "site.example:8123"},
		{"frps.example", msg.ResolveTunnelResp{ProxyType: "stcp", ServiceName: "docs"}, "docs"},
	} {
		c := NewController(ControllerParams{ServerAddr: tc.host, BindingResolver: func(_ context.Context, p, id, key string) (*msg.ResolveTunnelResp, error) {
			require.Empty(t, p)
			return &tc.binding, nil
		}})
		r, err := c.lookupTunnel(context.Background(), "", testTunnelLookupID, testTunnelLookupKey)
		require.NoError(t, err)
		require.Equal(t, tc.want, r.Address)
		require.Equal(t, tc.binding.ProxyType, r.Type)
	}
}
