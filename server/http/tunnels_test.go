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
	"fmt"
	"net"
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
	router.HandleFunc("/api/v2/system/tunnels", handler).Methods(http.MethodGet, http.MethodPost, http.MethodPut)
	router.HandleFunc("/api/v2/system/tunnels/{id}", handler).Methods(http.MethodDelete, http.MethodPut)
	return cfg, rc, store, router
}

func rangesOf(ports []int) []types.PortsRange {
	out := make([]types.PortsRange, 0, len(ports))
	for _, port := range ports {
		out = append(out, types.PortsRange{Single: port})
	}
	return out
}

// A TCP ephemeral port alone does not guarantee the UDP port is free.
func freeTunnelPort(t *testing.T) int {
	t.Helper()
	for range 10 {
		udp, err := net.ListenPacket("udp", "127.0.0.1:0")
		require.NoError(t, err)
		port := udp.LocalAddr().(*net.UDPAddr).Port
		tcp, err := net.Listen("tcp", udp.LocalAddr().String())
		require.NoError(t, udp.Close())
		if err == nil {
			require.NoError(t, tcp.Close())
			return port
		}
	}
	t.Fatal("no free TCP/UDP port pair on loopback")
	return 0
}

func tunnelRequest(t *testing.T, router http.Handler, method, target, body string, status int) []byte {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("X-Frp-Dashboard", "1")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, status, rec.Code, "%s %s", method, target)
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	return rec.Body.Bytes()
}

func TestTunnelAPIOneTimeKeyAndPersistence(t *testing.T) {
	port := freeTunnelPort(t)
	_, _, _, router := tunnelFixture(t, port, 7102)
	listRec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v2/system/tunnels", nil)
	req.Header.Set("X-Frp-Dashboard", "1")
	router.ServeHTTP(listRec, req)
	require.Equal(t, http.StatusOK, listRec.Code)
	var envelope v2EnvelopeForTest[tunnelList]
	require.NoError(t, json.Unmarshal(listRec.Body.Bytes(), &envelope))
	require.False(t, envelope.Data.Enabled)
	require.True(t, envelope.Data.Editable)
	require.Equal(t, fmt.Sprintf("%d,7102", port), envelope.Data.AllowPortsStr)
	require.Contains(t, listRec.Body.String(), `"tunnels":[]`)

	var envelopeCreated v2EnvelopeForTest[issuedTunnel]
	createdBody := tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		`{"type":"tcp","remotePort":0}`, http.StatusOK)
	require.NoError(t, json.Unmarshal(createdBody, &envelopeCreated))
	issued := envelopeCreated.Data
	require.Equal(t, port, issued.RemotePort)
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
	port := freeTunnelPort(t)
	_, _, _, router := tunnelFixture(t, 7101, port)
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
		fmt.Sprintf(`{"type":"udp","remotePort":%d}`, port), http.StatusOK), &createdBody))
	issued := createdBody.Data
	tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		fmt.Sprintf(`{"type":"tcp","remotePort":%d}`, port), http.StatusConflict)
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
	free := freeTunnelPort(t)
	rc.ApplyPortPolicy(rangesOf([]int{free}), true)
	var createdBody v2EnvelopeForTest[issuedTunnel]
	require.NoError(t, json.Unmarshal(tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		`{"type":"tcp","remotePort":0}`, http.StatusOK), &createdBody))
	issued := createdBody.Data
	require.Equal(t, free, issued.RemotePort)

	// A claimed runtime port is not issued again, even if it remains bound.
	port, err := rc.TCPPortManager.Acquire("active", issued.RemotePort)
	require.NoError(t, err)
	defer rc.TCPPortManager.Release(port)
	tunnelRequest(t, router, http.MethodPost, "/api/v2/system/tunnels",
		`{"type":"udp","remotePort":0}`, http.StatusConflict)
	// A legacy claim has no tunnel ID. It must not appear as the owner.
	var envelope v2EnvelopeForTest[tunnelList]
	require.NoError(t, json.Unmarshal(tunnelRequest(t, router, http.MethodGet,
		"/api/v2/system/tunnels", "", http.StatusOK), &envelope))
	require.Len(t, envelope.Data.Tunnels, 1)
	require.False(t, envelope.Data.Tunnels[0].Active)
	require.True(t, envelope.Data.Tunnels[0].PortConflict)

	// Once excluded from the live range, existing bindings list as disallowed.
	rc.ApplyPortPolicy(rangesOf([]int{7105}), false)
	envelope = v2EnvelopeForTest[tunnelList]{}
	require.NoError(t, json.Unmarshal(tunnelRequest(t, router, http.MethodGet,
		"/api/v2/system/tunnels", "", http.StatusOK), &envelope))
	require.Equal(t, "7105", envelope.Data.AllowPortsStr)
	require.Len(t, envelope.Data.Tunnels, 1)
	require.False(t, envelope.Data.Tunnels[0].Allowed)
	require.False(t, envelope.Data.Tunnels[0].PortConflict)
}

func TestTunnelAPISkipsListenersOutsideFRP(t *testing.T) {
	// These listeners are deliberately not in either frps port manager.
	tcp, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer tcp.Close()
	udp, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer udp.Close()
	busyTCP := tcp.Addr().(*net.TCPAddr).Port
	busyUDP := udp.LocalAddr().(*net.UDPAddr).Port
	const path = "/api/v2/system/tunnels"
	for _, protocol := range []string{"tcp", "udp"} {
		t.Run(protocol, func(t *testing.T) {
			_, rc, store, router := tunnelFixture(t, 7000, 7001, busyTCP, busyUDP)
			create := func(port, want int) []byte {
				body := fmt.Sprintf(`{"type":%q,"remotePort":%d}`, protocol, port)
				return tunnelRequest(t, router, http.MethodPost, path, body, want)
			}
			for _, port := range []int{busyTCP, busyUDP, 7000, 7001, 0} {
				create(port, http.StatusConflict)
			}
			require.False(t, store.Enabled(), "a failed first issuance must not change authentication")
			require.Empty(t, store.List())

			// Add one usable alternative to the same live pool.
			port := freeTunnelPort(t)
			rc.ApplyPortPolicy(rangesOf([]int{7000, 7001, busyTCP, busyUDP, port}), true)
			var created v2EnvelopeForTest[issuedTunnel]
			require.NoError(t, json.Unmarshal(create(0, http.StatusOK), &created))
			require.Equal(t, port, created.Data.RemotePort)
			require.True(t, rc.TCPPortManager.IsAvailable(port))
			require.True(t, rc.UDPPortManager.IsAvailable(port))
			create(0, http.StatusConflict)
			require.Len(t, store.List(), 1)
		})
	}
}

func TestTunnelRouteAPI(t *testing.T) {
	cfg, rc, store, router := tunnelFixture(t)
	const url = "/api/v2/system/tunnels"
	const route = `{"type":"http","domain":"Docs.Example."}`
	tunnelRequest(t, router, "POST", url, route, 400)
	cfg.VhostHTTPPort = 8080
	cfg.VhostHTTPSPort = 8443
	cfg.TCPMuxHTTPConnectPort = 3128
	rc.InitPortManagers(cfg)
	for _, body := range []string{route, `{"type":"https","domain":"docs.example"}`, `{"type":"tcpmux","domain":"docs.example"}`, `{"type":"stcp","serviceName":"alpha"}`, `{"type":"sudp","serviceName":"beta"}`, `{"type":"xtcp","serviceName":"gamma"}`} {
		var result v2EnvelopeForTest[issuedTunnel]
		require.NoError(t, json.Unmarshal(tunnelRequest(t, router, "POST", url, body, 200), &result))
		b := result.Data
		if b.Type == "http" {
			require.Equal(t, "/", b.Path)
			require.Equal(t, "docs.example", b.Domain)
		}
		list := string(tunnelRequest(t, router, "GET", url, "", 200))
		require.NotContains(t, list, b.Key)
		if b.ServiceName != "" {
			require.Equal(t, (v1.TunnelAuth{TunnelID: b.ID, TunnelKey: b.Key}).VisitorKey(), b.VisitorKey)
			require.NotContains(t, list, b.VisitorKey)
		} else {
			require.Empty(t, b.VisitorKey)
		}
		tunnelRequest(t, router, "POST", url, body, 409)
		tunnelRequest(t, router, "PUT", url+"/"+b.ID, strings.TrimSuffix(body, "}")+`,"disabled":true}`, 200)
		_, ok := store.Lookup(b.ID, b.Key, "")
		require.False(t, ok)
		tunnelRequest(t, router, "PUT", url+"/"+b.ID, body, 200)
		_, ok = store.Lookup(b.ID, b.Key, "")
		require.True(t, ok)
	}
	tunnelRequest(t, router, "PUT", url, `{"disabledTypes":["http"]}`, 200)
	tunnelRequest(t, router, "POST", url, `{"type":"http","domain":"other.example"}`, 400)
	tunnelRequest(t, router, "PUT", url, `{"disabledTypes":[]}`, 200)
	tunnelRequest(t, router, "POST", url, `{"type":"http","domain":"other.example"}`, 200)
}

func TestDescribeTunnelOwnership(t *testing.T) {
	for _, protocol := range []string{"tcp", "udp"} {
		t.Run(protocol, func(t *testing.T) {
			cfg := &v1.ServerConfig{ProxyBindAddr: "127.0.0.1"}
			rc := &controller.ResourceController{}
			rc.InitPortManagers(cfg)
			defer rc.Close()
			manager, other := rc.TCPPortManager, "udp"
			if protocol == "udp" {
				manager, other = rc.UDPPortManager, "tcp"
			}
			port, err := manager.AcquireWithTunnel("proxy", 0, "owner")
			require.NoError(t, err)
			rc.ApplyPortPolicy(rangesOf([]int{port}), false)
			check := func(id, typ string, allowed, active, conflict bool) {
				t.Helper()
				current, release := rc.BeginPortRegistration()
				defer release()
				binding := tunnel.Binding{ID: id, Type: typ, RemotePort: port}
				want := tunnelView{Binding: binding, Allowed: allowed, Active: active, PortConflict: conflict}
				require.Equal(t, want, describeTunnel(current, rc, binding))
			}
			check("owner", protocol, true, true, false)
			check("different-id", protocol, true, false, true)
			check("owner", other, true, false, true)
			rc.ApplyPortPolicy(nil, false)
			check("owner", protocol, false, true, false)
			rc.ApplyPortPolicy(rangesOf([]int{port}), true)
			manager.Release(port)
			check("owner", protocol, true, false, false)
		})
	}
}
