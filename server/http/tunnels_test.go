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
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/pkg/config/types"
	v1 "github.com/fatedier/frp/pkg/config/v1"
	httppkg "github.com/fatedier/frp/pkg/util/http"
	"github.com/fatedier/frp/server/controller"
	"github.com/fatedier/frp/server/tunnel"
)

func tunnelFixture(t *testing.T, pool ...int) (*v1.ServerConfig, *controller.ResourceController, *tunnel.Store, http.Handler) {
	t.Helper()
	allow := rangesOf(pool)
	cfg := &v1.ServerConfig{
		BindPort:      7000,
		WebServer:     v1.WebServerConfig{Port: 7001, Password: "private-setting"},
		AllowPorts:    allow,
		ProxyBindAddr: "127.0.0.1",
	}
	rc := &controller.ResourceController{}
	rc.InitPortManagers(cfg)
	rc.ApplyPortPolicy(allow, false)
	t.Cleanup(func() { _ = rc.Close() })
	store, err := tunnel.Open(filepath.Join(t.TempDir(), "frps.toml"))
	require.NoError(t, err)
	rc.Tunnels = store
	handler := httppkg.MakeHTTPHandlerFuncV2(NewTunnelHandler(cfg, rc, store))
	router := mux.NewRouter()
	router.HandleFunc("/api/v2/system/tunnels", handler).Methods(http.MethodGet, http.MethodPost)
	router.HandleFunc("/api/v2/system/tunnels/{id}", handler).Methods(http.MethodDelete)
	return cfg, rc, store, router
}

func rangesOf(ports []int) []types.PortsRange {
	out := make([]types.PortsRange, 0, len(ports))
	for _, port := range ports {
		out = append(out, types.PortsRange{Single: port})
	}
	return out
}

func tunnelRequest(t *testing.T, router http.Handler, method, target, body string, status int) []byte {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("X-Frp-Dashboard", "1")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, status, rec.Code, rec.Body.String())
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	return rec.Body.Bytes()
}

func TestTunnelAPIOneTimeKeyAndPersistence(t *testing.T) {
	_, _, _, router := tunnelFixture(t, 7101, 7102)
	listRec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v2/system/tunnels", nil)
	req.Header.Set("X-Frp-Dashboard", "1")
	router.ServeHTTP(listRec, req)
	require.Equal(t, http.StatusOK, listRec.Code)
	var envelope v2EnvelopeForTest[tunnelList]
	require.NoError(t, json.Unmarshal(listRec.Body.Bytes(), &envelope))
	require.False(t, envelope.Data.Enabled)
	require.True(t, envelope.Data.Editable)
	require.Equal(t, "7101,7102", envelope.Data.AllowPortsStr)
	require.Contains(t, listRec.Body.String(), `"tunnels":[]`)

	var envelopeCreated v2EnvelopeForTest[issuedTunnel]
	createdBody := tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		`{"type":"tcp","remotePort":0}`, http.StatusOK)
	require.NoError(t, json.Unmarshal(createdBody, &envelopeCreated))
	issued := envelopeCreated.Data
	require.Equal(t, 7101, issued.RemotePort, "payload: %+v", issued)
	require.Equal(t, "tcp", issued.Type)
	require.Len(t, issued.ID, 32)
	require.Len(t, issued.Key, 64)

	// Only the creation response contains the key.
	raw := tunnelRequest(t, router, http.MethodGet, "/api/v2/system/tunnels", "", http.StatusOK)
	require.NotContains(t, string(raw), issued.Key)
	require.Contains(t, string(raw), issued.ID)
	var again v2EnvelopeForTest[tunnelList]
	require.NoError(t, json.Unmarshal(raw, &again))
	require.True(t, again.Data.Enabled)
	require.True(t, again.Data.Tunnels[0].Allowed)
	require.False(t, again.Data.Tunnels[0].PortConflict, "a binding is not claimed until a proxy registers")

}

func TestTunnelAPIValidationAndRevocation(t *testing.T) {
	_, _, _, router := tunnelFixture(t, 7101, 7102)
	tunnelRequest(t, router, http.MethodGet, "/api/v2/system/tunnels", "", http.StatusOK)
	for _, body := range []string{
		`{"type":"http","remotePort":0}`,
		`{"type":"tcp"}`,
		`{"type":"tcp","remotePort":-1}`,
		`{"type":"tcp","remotePort":7103}`,
		`{"type":"tcp","remotePort":0,"extra":true}`,
		`{"type":"tcp","remotePort":0} {}`,
	} {
		tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels", body, http.StatusBadRequest)
	}

	var createdBody v2EnvelopeForTest[issuedTunnel]
	require.NoError(t, json.Unmarshal(tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		`{"type":"udp","remotePort":7102}`, http.StatusOK), &createdBody))
	issued := createdBody.Data
	tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		`{"type":"tcp","remotePort":7102}`, http.StatusConflict)
	tunnelRequest(t, router, http.MethodDelete, "/api/v2/system/tunnels/not-found", "", http.StatusConflict)
	tunnelRequest(t, router, http.MethodDelete, "/api/v2/system/tunnels/"+issued.ID, "", http.StatusOK)
	var raw []byte
	raw = tunnelRequest(t, router, http.MethodGet, "/api/v2/system/tunnels", "", http.StatusOK)
	var list v2EnvelopeForTest[tunnelList]
	require.NoError(t, json.Unmarshal(raw, &list))
	require.True(t, list.Data.Enabled)
	require.Empty(t, list.Data.Tunnels)
}

func TestTunnelAPILivePolicyAndReadOnly(t *testing.T) {
	cfg, rc, _, router := tunnelFixture(t, 7101)
	// No password or a static assets build cannot change bindings.
	cfg.WebServer.Password = ""
	tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		`{"type":"tcp","remotePort":0}`, http.StatusForbidden)
	cfg.WebServer.Password = "private-setting"
	cfg.WebServer.AssetsDir = "/static"
	tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		`{"type":"tcp","remotePort":0}`, http.StatusForbidden)
	cfg.WebServer.AssetsDir = ""

	// Update the live policy without replacing startup config.
	rc.ApplyPortPolicy(rangesOf([]int{7102}), true)
	var createdBody v2EnvelopeForTest[issuedTunnel]
	require.NoError(t, json.Unmarshal(tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		`{"type":"tcp","remotePort":0}`, http.StatusOK), &createdBody))
	issued := createdBody.Data
	require.Equal(t, 7102, issued.RemotePort)

	// A claimed runtime port is not issued again, even if it remains bound.
	port, err := rc.TCPPortManager.Acquire("active", issued.RemotePort)
	require.NoError(t, err)
	defer rc.TCPPortManager.Release(port)
	tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		`{"type":"udp","remotePort":0}`, http.StatusConflict)

	// Once excluded from the live range, existing bindings list as disallowed.
	rc.ApplyPortPolicy(rangesOf([]int{7105}), false)
	var envelope v2EnvelopeForTest[tunnelList]
	require.NoError(t, json.Unmarshal(tunnelRequest(t, router, http.MethodGet,
		"/api/v2/system/tunnels", "", http.StatusOK), &envelope))
	require.Equal(t, "7105", envelope.Data.AllowPortsStr)
	require.Len(t, envelope.Data.Tunnels, 1)
	require.False(t, envelope.Data.Tunnels[0].Allowed)
	require.False(t, envelope.Data.Tunnels[0].PortConflict)
}
