// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/update"
	netpkg "github.com/fatedier/frp/pkg/util/net"
)

const (
	updatePath  = "/api/update"
	manualCheck = `{"action":"check"}`
	autoCheck   = `{"action":"auto"}`
)

type updateFixture struct {
	t          *testing.T
	h          http.Handler
	cookie     *http.Cookie
	u          *dashboardUpdater
	release    update.Release
	calls      []string
	checkErr   error
	fetchErr   error
	installErr error
}

func updateHandler(cfg v1.WebServerConfig, u *dashboardUpdater) http.Handler {
	s := &Server{router: mux.NewRouter(), authMiddleware: netpkg.NewHTTPAuthMiddleware(cfg.User, cfg.Password).Middleware}
	s.registerDashboard(cfg, nil)
	s.registerUpdates(cfg, u)
	return s.router
}

// Exercise the actual dashboard session, handler and cache, but never fetch or install a binary.
func newUpdateFixture(t *testing.T, allow bool) *updateFixture {
	t.Helper()
	cfg := v1.WebServerConfig{User: "operator", Password: "example", AllowUpdate: allow}
	f := &updateFixture{
		t: t, u: newDashboardUpdater("frpc", cfg.AllowUpdate),
		release: update.Release{
			Version: "0.73.0-ui.10", File: "frp_0.73.0-ui.10_windows_amd64.zip", Size: 3,
			SHA256: "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", // abc
		},
	}
	f.u.status.Current = "0.73.0-ui.9" // Independent of the version being built.
	f.u.check = func(_ context.Context, product, goos, arch string) (update.Release, error) {
		require.Equal(t, []string{"frpc", runtime.GOOS, runtime.GOARCH}, []string{product, goos, arch})
		f.calls = append(f.calls, "check")
		return f.release, f.checkErr
	}
	f.u.download = func(_ context.Context, r update.Release) ([]byte, error) {
		require.Equal(t, f.release, r)
		f.calls = append(f.calls, "download")
		return []byte("abc"), f.fetchErr
	}
	f.u.install = func(product string, r update.Release, data []byte) error {
		require.Equal(t, "frpc", product)
		require.Equal(t, f.release, r)
		require.Equal(t, "abc", string(data))
		f.calls = append(f.calls, "install")
		return f.installErr
	}
	f.h = updateHandler(cfg, f.u)
	login := respond(f.h, dashboardRequest("POST", "/api/session", dashboardLogin, nil))
	require.Equal(t, http.StatusNoContent, login.Code)
	f.cookie = login.Result().Cookies()[0]
	return f
}

func (f *updateFixture) request(body string) *httptest.ResponseRecorder {
	method := http.MethodPost
	if body == "" {
		method = http.MethodGet
	}
	return respond(f.h, dashboardRequest(method, updatePath, body, f.cookie))
}

func (f *updateFixture) status(body string, code int) updateStatus {
	f.t.Helper()
	res := f.request(body)
	require.Equal(f.t, code, res.Code)
	require.Equal(f.t, "no-store", res.Header().Get("Cache-Control"))
	require.Equal(f.t, "nosniff", res.Header().Get("X-Content-Type-Options"))
	var status updateStatus
	require.NoError(f.t, json.Unmarshal(res.Body.Bytes(), &status))
	return status
}

func updateAction(action string, r update.Release, confirm bool) string {
	return fmt.Sprintf(`{"action":%q,"version":%q,"sha256":%q,"confirm":%t}`, action, r.Version, r.SHA256, confirm)
}

func TestDashboardUpdateAuthentication(t *testing.T) {
	f := newUpdateFixture(t, true)
	open := updateHandler(v1.WebServerConfig{}, f.u)
	userOnly := updateHandler(v1.WebServerConfig{User: "operator"}, f.u)
	login := respond(userOnly, dashboardRequest("POST", "/api/session", `{"username":"operator"}`, nil))
	require.Equal(t, http.StatusNoContent, login.Code)
	cookie := login.Result().Cookies()[0]
	for _, method := range []string{"GET", "POST"} {
		require.Equal(t, http.StatusForbidden, respond(open, dashboardRequest(method, updatePath, manualCheck, nil)).Code)
		require.Equal(t, http.StatusForbidden, respond(userOnly, dashboardRequest(method, updatePath, manualCheck, cookie)).Code)
		require.Equal(t, http.StatusUnauthorized, respond(f.h, dashboardRequest(method, updatePath, manualCheck, nil)).Code)
		for header, value := range map[string]string{"Origin": "https://other.example", "Sec-Fetch-Site": "cross-site", dashboardHeader: "2"} {
			r := dashboardRequest(method, updatePath, manualCheck, f.cookie)
			r.Header.Set(header, value)
			require.Equal(t, http.StatusForbidden, respond(f.h, r).Code, header)
		}
		r := dashboardRequest(method, updatePath, manualCheck, f.cookie)
		r.Header.Del(dashboardHeader)
		r.SetBasicAuth("operator", "example")
		require.Equal(t, http.StatusForbidden, respond(f.h, r).Code)
	}
	require.Equal(t, "idle", f.status("", http.StatusOK).State)
	respond(f.h, dashboardRequest("DELETE", "/api/session", "", f.cookie))
	require.Equal(t, http.StatusUnauthorized, f.request(manualCheck).Code)
	require.Empty(t, f.calls)
}

func TestDashboardUpdateRequestValidation(t *testing.T) {
	f := newUpdateFixture(t, true)
	r := dashboardRequest("POST", updatePath, manualCheck, f.cookie)
	r.Header.Set("Content-Type", "text/plain")
	require.Equal(t, http.StatusUnsupportedMediaType, respond(f.h, r).Code)
	for _, body := range []string{
		`{}`, `{"action":"unknown"}`, `{"action":"check","url":"https://example.org"}`,
		`{"action":"install","file":"other"}`, manualCheck + "{}", manualCheck + strings.Repeat(" ", 1024),
	} {
		require.Equal(t, http.StatusBadRequest, f.request(body).Code, body)
	}
	f.u.mu.Lock()
	defer f.u.mu.Unlock()
	require.Equal(t, http.StatusConflict, f.request(manualCheck).Code)
	require.Empty(t, f.calls)
}

func TestDashboardUpdateCheckCache(t *testing.T) {
	f := newUpdateFixture(t, false)
	initial := f.status("", http.StatusOK)
	require.Equal(t, "idle", initial.State)
	require.Equal(t, "frpc", initial.Product)
	require.Equal(t, runtime.GOOS+"/"+runtime.GOARCH, initial.Platform)
	require.False(t, initial.AllowUpdate)
	require.Empty(t, f.calls)
	available := f.status(autoCheck, http.StatusOK)
	require.Equal(t, "available", available.State)
	require.Equal(t, f.release, update.Release{Version: available.Latest, File: available.File, SHA256: available.SHA256, Size: available.Size})
	require.Equal(t, available, f.status(manualCheck, http.StatusOK))
	f.u.checked = time.Now().Add(-11 * time.Hour)
	require.Equal(t, available, f.status(autoCheck, http.StatusOK))
	require.Len(t, f.calls, 1)
	f.u.checked = time.Now().Add(-16 * time.Second)
	f.status(manualCheck, http.StatusOK)
	require.Len(t, f.calls, 2)
	f.u.checked = time.Now().Add(-13 * time.Hour)
	f.status(autoCheck, http.StatusOK)
	require.Len(t, f.calls, 3)
}

func TestDashboardUpdateCheckStates(t *testing.T) {
	for _, tc := range []struct {
		version string
		err     error
		state   string
		reason  string
	}{
		{"0.73.0-ui.9", nil, "current", ""}, {"0.73.0-ui.9", update.ErrMissing, "current", ""},
		{"0.73.0-ui.8", update.ErrMissing, "ahead", ""}, {"0.73.0-ui.10", update.ErrMissing, "failed", "missing"},
		{"invalid", nil, "failed", "invalid"}, {"", update.ErrInvalid, "failed", "invalid"},
		{"", update.ErrLimited, "failed", "limited"}, {"", update.ErrUnsupported, "failed", "unsupported"},
		{"", update.ErrNetwork, "failed", "network"},
	} {
		f := newUpdateFixture(t, false)
		require.Equal(t, "available", f.status(manualCheck, http.StatusOK).State)
		f.u.checked = time.Time{}
		f.release, f.checkErr = update.Release{Version: tc.version}, tc.err
		status := f.status(manualCheck, http.StatusOK)
		require.Equal(t, tc.state, status.State, tc)
		require.Equal(t, tc.reason, status.Error, tc)
		require.Empty(t, status.File)
		require.Empty(t, status.SHA256)
		require.Zero(t, status.Size)
	}
}

func TestDashboardUpdateBindsSelection(t *testing.T) {
	for _, action := range []string{"download", "install"} {
		f := newUpdateFixture(t, true)
		stale := func(r update.Release) {
			t.Helper()
			require.Equal(t, "stale", f.status(updateAction(action, r, true), http.StatusConflict).Error)
		}
		stale(f.release)
		f.status(manualCheck, http.StatusOK)
		changed := f.release
		changed.Version = "0.73.0-ui.11"
		stale(changed)
		changed = f.release
		changed.SHA256 = strings.Repeat("a", 64)
		stale(changed)
		f.u.checked = time.Now().Add(-13 * time.Hour)
		stale(f.release)
		require.Equal(t, []string{"check"}, f.calls)
	}
}

func TestDashboardUpdateDownloadOnly(t *testing.T) {
	f := newUpdateFixture(t, false)
	f.status(manualCheck, http.StatusOK)
	require.Equal(t, "disabled", f.status(updateAction("install", f.release, true), http.StatusForbidden).Error)
	res := f.request(updateAction("download", f.release, false))
	require.Equal(t, http.StatusOK, res.Code)
	require.Equal(t, "application/octet-stream", res.Header().Get("Content-Type"))
	require.Equal(t, "3", res.Header().Get("Content-Length"))
	media, params, err := mime.ParseMediaType(res.Header().Get("Content-Disposition"))
	require.NoError(t, err)
	require.Equal(t, "attachment", media)
	require.Equal(t, f.release.File, params["filename"])
	require.Equal(t, "abc", res.Body.String())
	require.Equal(t, "available", f.status("", http.StatusOK).State)
	require.Equal(t, []string{"check", "download"}, f.calls)
}

func TestDashboardUpdateInstallOnce(t *testing.T) {
	f := newUpdateFixture(t, true)
	require.True(t, f.status(manualCheck, http.StatusOK).AllowUpdate)
	require.Equal(t, "disabled", f.status(updateAction("install", f.release, false), http.StatusForbidden).Error)
	install := updateAction("install", f.release, true)
	require.Equal(t, "pending", f.status(install, http.StatusOK).State)
	require.Equal(t, "stale", f.status(install, http.StatusConflict).Error)
	f.u.checked = time.Time{}
	for _, body := range []string{"", manualCheck, autoCheck} {
		require.Equal(t, "pending", f.status(body, http.StatusOK).State)
	}
	require.Equal(t, []string{"check", "check", "download", "install"}, f.calls)
}

func TestDashboardUpdateRevalidatesBeforeInstall(t *testing.T) {
	for _, change := range []func(*update.Release){
		func(r *update.Release) { r.Version = "0.73.0-ui.11" },
		func(r *update.Release) { r.SHA256 = strings.Repeat("a", 64) },
		func(r *update.Release) { r.File = "other.zip" },
		func(r *update.Release) { r.Size++ },
	} {
		f := newUpdateFixture(t, true)
		f.status(manualCheck, http.StatusOK)
		install := updateAction("install", f.release, true)
		change(&f.release)
		res := f.status(install, http.StatusConflict)
		require.Equal(t, "stale", res.Error)
		require.Equal(t, "idle", res.State)
		require.True(t, f.u.checked.IsZero())
		require.Equal(t, []string{"check", "check"}, f.calls)
	}
}

func TestDashboardUpdateInstallFailures(t *testing.T) {
	for _, tc := range []struct {
		check, download, install error
		code                     int
		reason                   string
		calls                    []string
	}{
		{update.ErrLimited, nil, nil, http.StatusBadGateway, "limited", []string{"check", "check"}},
		{nil, update.ErrChecksum, nil, http.StatusBadGateway, "checksum", []string{"check", "check", "download"}},
		{nil, nil, errors.New("private detail"), http.StatusInternalServerError, "install", []string{"check", "check", "download", "install"}},
	} {
		f := newUpdateFixture(t, true)
		f.status(manualCheck, http.StatusOK)
		f.checkErr, f.fetchErr, f.installErr = tc.check, tc.download, tc.install
		res := f.status(updateAction("install", f.release, true), tc.code)
		require.Equal(t, tc.reason, res.Error)
		require.Equal(t, tc.calls, f.calls)
		require.Equal(t, "available", f.status("", http.StatusOK).State)
	}
}

func TestDashboardUpdateCancelBeforeInstall(t *testing.T) {
	f := newUpdateFixture(t, true)
	f.status(manualCheck, http.StatusOK)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	download := f.u.download
	f.u.download = func(ctx context.Context, r update.Release) ([]byte, error) {
		data, err := download(ctx, r)
		cancel()
		return data, err
	}
	r := dashboardRequest("POST", updatePath, updateAction("install", f.release, true), f.cookie)
	respond(f.h, r.WithContext(ctx))
	require.Equal(t, "available", f.status("", http.StatusOK).State)
	require.Equal(t, []string{"check", "check", "download"}, f.calls)
}
