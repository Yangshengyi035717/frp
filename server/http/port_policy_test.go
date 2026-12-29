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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/pkg/config"
	"github.com/fatedier/frp/pkg/config/types"
	v1 "github.com/fatedier/frp/pkg/config/v1"
	httppkg "github.com/fatedier/frp/pkg/util/http"
	"github.com/fatedier/frp/server/controller"
	"github.com/fatedier/frp/server/http/model"
)

func policyRequest(t *testing.T, handler httppkg.APIHandler, body string, status int) portPolicyView {
	t.Helper()
	method := http.MethodGet
	if body != "" {
		method = http.MethodPost
	}
	r := httptest.NewRequest(method, "/api/v2/system/port-policy", strings.NewReader(body))
	r.Header.Set("X-Frp-Dashboard", "1")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	httppkg.MakeHTTPHandlerFuncV2(handler)(w, r)
	require.Equal(t, status, w.Code)
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	require.NotContains(t, w.Body.String(), "private-setting")
	var envelope v2EnvelopeForTest[portPolicyView]
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &envelope))
	require.Equal(t, status, envelope.Code)
	return envelope.Data
}

func TestDashboardPortPolicyPersistence(t *testing.T) {
	file := filepath.Join(t.TempDir(), "frps.toml")
	const src = "# keep this line\nbindPort = 7000\n[webServer]\nport = 7001\npassword = 'private-setting'\n"
	require.NoError(t, os.WriteFile(file, []byte(src), 0o600))
	active, _, err := config.LoadServerConfig(file, true)
	require.NoError(t, err)
	h := NewPortPolicyHandler(active, file)
	initial := policyRequest(t, h, "", 200)
	require.True(t, initial.Editable)
	require.NotEmpty(t, initial.Revision)
	require.Empty(t, initial.AllowPortsStr)
	require.False(t, initial.PendingRestart)
	body := `{"allowPortsStr":"20000-20099, 21000","autoAssignPortsOnly":true,"revision":"` + initial.Revision + `"}`
	updated := policyRequest(t, h, body, 200)
	require.NotEqual(t, initial.Revision, updated.Revision)
	require.True(t, updated.PendingRestart)
	require.True(t, updated.AutoAssignPortsOnly)
	require.Equal(t, "20000-20099,21000", updated.AllowPortsStr)
	require.Equal(t, updated, policyRequest(t, h, "", 200))
	require.Empty(t, active.AllowPorts)
	require.False(t, active.AutoAssignPortsOnly)
	policyRequest(t, h, body, 409)
	saved, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Contains(t, string(saved), src)
	restarted, _, err := config.LoadServerConfig(file, true)
	require.NoError(t, err)
	after := policyRequest(t, NewPortPolicyHandler(restarted, file), "", 200)
	require.False(t, after.PendingRestart)
	require.Equal(t, updated.AllowPortsStr, after.AllowPortsStr)
	require.True(t, after.AutoAssignPortsOnly)
	// An unrelated change on disk must not be overwritten by an open editor.
	external := append(saved, []byte("# edited externally\n")...)
	require.NoError(t, os.WriteFile(file, external, 0o600))
	policyRequest(t, h, strings.Replace(body, initial.Revision, updated.Revision, 1), 409)
	actual, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, external, actual)
}

func TestDashboardPortPolicyHotReload(t *testing.T) {
	file := filepath.Join(t.TempDir(), "frps.toml")
	require.NoError(t, os.WriteFile(file, []byte("bindPort = 7000\n"), 0o600))
	c := newV2TestController(t)
	c.serverCfg.WebServer.Password = "private-setting"
	rc := &controller.ResourceController{}
	rc.InitPortManagers(c.serverCfg)
	defer rc.Close()
	c.PortPolicy = rc
	h := c.PortPolicyHandler(file)
	router := newV2TestRouter(c)
	checkActive := func(ranges string, autoOnly bool) {
		t.Helper()
		legacy := decodeResponse[model.ServerInfoResp](t, performRequest(router, "/api/serverinfo"))
		system := decodeResponse[v2EnvelopeForTest[model.V2SystemInfoResp]](t, performRequest(router, "/api/v2/system/info"))
		require.Equal(t, ranges, legacy.AllowPortsStr)
		require.Equal(t, ranges, system.Data.Config.AllowPortsStr)
		require.Equal(t, autoOnly, legacy.AutoAssignPortsOnly)
		require.Equal(t, autoOnly, system.Data.Config.AutoAssignPortsOnly)
	}

	initial := policyRequest(t, h, "", 200)
	require.True(t, initial.HotReload)
	checkActive("", false)
	body := `{"allowPortsStr":"7002-7500","autoAssignPortsOnly":true,"revision":"` + initial.Revision + `"}`
	saved := policyRequest(t, h, body, 200)
	require.False(t, saved.PendingRestart)
	require.Equal(t, "7002-7500", saved.ActiveAllowPortsStr)
	require.True(t, saved.ActiveAutoAssignPortsOnly)
	require.Equal(t, saved, policyRequest(t, h, "", 200))
	checkActive("7002-7500", true)
	require.Empty(t, c.serverCfg.AllowPorts, "startup config must remain immutable")
	require.False(t, rc.TCPPortManager.IsAllowed(7001))
	require.False(t, rc.UDPPortManager.IsAllowed(7501))

	// An external edit is not applied by a read, a stale save, or invalid input.
	external := []byte("allowPorts = [{ single = 8000 }]\nautoAssignPortsOnly = false\n")
	require.NoError(t, os.WriteFile(file, external, 0o600))
	manual := `{"allowPortsStr":"8000","autoAssignPortsOnly":false,"revision":"` + saved.Revision + `"}`
	policyRequest(t, h, manual, 409)
	pending := policyRequest(t, h, "", 200)
	require.True(t, pending.PendingRestart)
	require.Equal(t, "8000", pending.AllowPortsStr)
	require.Equal(t, saved.ActiveAllowPortsStr, pending.ActiveAllowPortsStr)
	manual = strings.Replace(manual, saved.Revision, pending.Revision, 1)
	policyRequest(t, h, strings.Replace(manual, "8000", "0", 1), 400)
	checkActive("7002-7500", true)

	// Apply even if the requested settings are already identical on disk.
	applied := policyRequest(t, h, manual, 200)
	require.False(t, applied.PendingRestart)
	require.False(t, applied.ActiveAutoAssignPortsOnly)
	checkActive("8000", false)
	require.True(t, rc.TCPPortManager.IsAllowed(8000))
	require.True(t, rc.UDPPortManager.IsAllowed(8000))

	// If the file becomes non-editable, retain the live policy in both views.
	require.NoError(t, os.WriteFile(file, []byte("# {{ .Envs.VALUE }}\n"), 0o600))
	policyRequest(t, h, body, 403)
	readOnly := policyRequest(t, h, "", 200)
	require.False(t, readOnly.Editable)
	require.Equal(t, "8000", readOnly.ActiveAllowPortsStr)
	checkActive("8000", false)
}

func TestDashboardPortPolicyReadOnly(t *testing.T) {
	file := filepath.Join(t.TempDir(), "frps.toml")
	const template = "# {{ .Envs.VALUE }}\n"
	require.NoError(t, os.WriteFile(file, []byte(template), 0o600))
	for _, tt := range []struct{ name, path, password, reason string }{
		{"no password", file, "", "auth"},
		{"no file", "", "test", "config"},
		{"unsupported format", "another.yaml", "test", "config"},
		{"template", file, "test", "config"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := NewPortPolicyHandler(&v1.ServerConfig{WebServer: v1.WebServerConfig{Password: tt.password}, AllowPorts: []types.PortsRange{{Single: 2222}}}, tt.path)
			info := policyRequest(t, h, "", 200)
			require.False(t, info.Editable)
			require.Equal(t, tt.reason, info.ReadOnlyReason)
			require.Equal(t, "2222", info.AllowPortsStr)
			policyRequest(t, h, `{"allowPortsStr":"2222","autoAssignPortsOnly":true,"revision":"outdated"}`, 403)
		})
	}
	content, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, template, string(content))
}

func TestDashboardPortPolicyValidation(t *testing.T) {
	for _, raw := range []string{"", "0", "2-1", "-1", "0-1", "65536", "1,", "80,80", "10-20,20-40", "10-20,15", "1,2-3,3", "+443", "5.1", "1-999999999999", strings.Repeat("4,", 256) + "10"} {
		require.Nil(t, parseDashboardPorts(raw), raw)
	}
	require.Equal(t, []types.PortsRange{{Single: 65535}, {Start: 1, End: 20}}, parseDashboardPorts("65535, 1 - 20"))
	file := filepath.Join(t.TempDir(), "frps.toml")
	require.NoError(t, os.WriteFile(file, []byte("bindPort=7000\n"), 0o600))
	h := NewPortPolicyHandler(&v1.ServerConfig{WebServer: v1.WebServerConfig{Password: "test"}}, file)
	for _, body := range []string{`{}`, `{"allowPortsStr":"80","revision":"1"}`, `{"allowPortsStr":"80","autoAssignPortsOnly":false,"revision":"1","other":true}`, `{"allowPortsStr":"","autoAssignPortsOnly":false,"revision":"1"}`, `{"allowPortsStr":"1-5,4","autoAssignPortsOnly":true,"revision":"1"}`, `{} {}`} {
		policyRequest(t, h, body, 400)
	}
	actual, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, "bindPort=7000\n", string(actual))
}
