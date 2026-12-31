// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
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
	f.u.cached = func(product string, r update.Release) string {
		if f.u.status.State == "ready" && f.u.release == r {
			return "/service/" + r.File
		}
		return ""
	}
	f.u.check = func(_ context.Context, product, goos, arch string) (update.Release, error) {
		require.Equal(t, []string{"frpc", runtime.GOOS, runtime.GOARCH}, []string{product, goos, arch})
		f.calls = append(f.calls, "check")
		return f.release, f.checkErr
	}
	f.u.stage = func(_ context.Context, product string, r update.Release, progress func(int64)) (string, error) {
		if product != "frpc" || r != f.release {
			t.Error("download selection changed")
		}
		f.calls = append(f.calls, "download")
		progress(r.Size)
		return "/service/" + r.File, f.fetchErr
	}
	f.u.prepare = func(_ context.Context, product string, r update.Release) (func() error, error) {
		require.Equal(t, "frpc", product)
		require.Equal(t, f.release, r)
		f.calls = append(f.calls, "install")
		if f.installErr != nil {
			return nil, f.installErr
		}
		return func() error {
			f.calls = append(f.calls, "restart")
			return nil
		}, nil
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
		`{"action":"download","archivePath":"/tmp/other"}`, `{"action":"restart","command":"other"}`,
		`{"action":"install","confirm":true}`,
		`{"action":"install","file":"other"}`, manualCheck + "{}", manualCheck + strings.Repeat(" ", 1024),
	} {
		require.Equal(t, http.StatusBadRequest, f.request(body).Code, body)
	}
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

func TestDashboardUpdateReadySurvivesTemporaryOutage(t *testing.T) {
	for _, err := range []error{update.ErrNetwork, update.ErrLimited} {
		f := newUpdateFixture(t, true)
		ready := f.ready()
		f.u.checked = time.Time{}
		f.checkErr = err
		got := f.status(manualCheck, http.StatusOK)
		require.Equal(t, "ready", got.State)
		require.Equal(t, ready.ArchivePath, got.ArchivePath)
		require.Equal(t, updateError(err), got.Error)
		// An outage must never bypass the final GitHub check.
		require.Equal(t, got.Error, f.status(updateAction("restart", f.release, true), http.StatusBadGateway).Error)
		require.NotContains(t, f.calls, "install")
	}
}

func TestDashboardUpdateReadDuringSlowCheck(t *testing.T) {
	f := newUpdateFixture(t, false)
	started, resume := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(resume) })
	defer unblock()
	f.u.check = func(context.Context, string, string, string) (update.Release, error) {
		close(started)
		<-resume
		return f.release, nil
	}
	finished := make(chan int, 1)
	go func() { finished <- f.request(manualCheck).Code }()
	<-started
	read := make(chan *httptest.ResponseRecorder, 1)
	go func() { read <- f.request("") }()
	select {
	case res := <-read:
		require.Equal(t, http.StatusOK, res.Code)
		require.Contains(t, res.Body.String(), `"state":"idle"`)
	case <-time.After(time.Second):
		t.Fatal("GET status blocked on GitHub check")
	}
	require.Equal(t, "concurrent", f.status(autoCheck, http.StatusConflict).Error)
	unblock()
	require.Equal(t, http.StatusOK, <-finished)
	require.Equal(t, "available", f.status("", http.StatusOK).State)
}

func (f *updateFixture) waitFor(state string) updateStatus {
	f.t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		s := f.status("", http.StatusOK)
		if s.State == state {
			return s
		}
		if time.Now().After(deadline) {
			f.t.Fatalf("expected %s, got %+v", state, s)
		}
		time.Sleep(time.Millisecond)
	}
}

func (f *updateFixture) ready() updateStatus {
	f.t.Helper()
	f.status(manualCheck, http.StatusOK)
	f.status(updateAction("download", f.release, false), http.StatusAccepted)
	return f.waitFor("ready")
}

func TestDashboardUpdateBindsSelection(t *testing.T) {
	for _, action := range []string{"download", "restart"} {
		f := newUpdateFixture(t, true)
		stale := func(r update.Release) {
			t.Helper()
			require.Equal(t, "stale", f.status(updateAction(action, r, true), http.StatusConflict).Error)
		}
		stale(f.release)
		if action == "restart" {
			f.ready()
		} else {
			f.status(manualCheck, http.StatusOK)
		}
		changed := f.release
		changed.Version = "0.73.0-ui.11"
		stale(changed)
		changed = f.release
		changed.SHA256 = strings.Repeat("a", 64)
		stale(changed)
		if action == "download" {
			f.u.checked = time.Now().Add(-13 * time.Hour)
			stale(f.release)
			require.Equal(t, []string{"check"}, f.calls)
		} else {
			require.Equal(t, []string{"check", "download"}, f.calls)
		}
	}
}

func TestDashboardUpdateDisabled(t *testing.T) {
	f := newUpdateFixture(t, false)
	f.u.cached = func(string, update.Release) string {
		t.Fatal("must not look up files when disabled")
		return ""
	}
	f.status(manualCheck, http.StatusOK)
	for _, action := range []string{"download", "restart", "cancel"} {
		require.Equal(t, "disabled", f.status(updateAction(action, f.release, true), http.StatusForbidden).Error)
	}
	require.Equal(t, []string{"check"}, f.calls)
}

func TestDashboardUpdateRediscoverArchive(t *testing.T) {
	f := newUpdateFixture(t, true)
	path := "/service/" + f.release.File
	f.u.cached = func(product string, r update.Release) string {
		require.Equal(t, "frpc", product)
		require.Equal(t, f.release, r)
		return path
	}
	ready := f.status(autoCheck, http.StatusOK)
	require.Equal(t, "ready", ready.State)
	require.Equal(t, f.release.Size, ready.Received)
	require.Equal(t, path, ready.ArchivePath)
	// An external move or failed verification must invalidate ready.
	path = ""
	f.u.checked = time.Time{}
	available := f.status(manualCheck, http.StatusOK)
	require.Equal(t, "available", available.State)
	require.Empty(t, available.ArchivePath)
	require.Zero(t, available.Received)
	require.Equal(t, []string{"check", "check"}, f.calls)
}

func TestDashboardUpdateCancelAndRetry(t *testing.T) {
	f := newUpdateFixture(t, true)
	f.status(manualCheck, http.StatusOK)
	get := updateAction("download", f.release, false)
	oldID := ""
	for _, outcome := range []error{update.ErrNetwork, context.Canceled, nil} {
		cancelled, cleaned := make(chan struct{}), make(chan struct{})
		unblock := sync.OnceFunc(func() { close(cleaned) })
		t.Cleanup(unblock)
		f.u.stage = func(ctx context.Context, product string, r update.Release, progress func(int64)) (string, error) {
			select {
			case <-ctx.Done():
			case <-t.Context().Done():
				return "", ctx.Err()
			}
			close(cancelled)
			<-cleaned
			return "/service/" + r.File, outcome
		}
		s := f.status(get, http.StatusAccepted)
		require.NotEmpty(t, s.DownloadID)
		require.NotEqual(t, oldID, s.DownloadID)
		req := updateRequest{Action: "cancel", Version: s.Latest, SHA256: s.SHA256, DownloadID: s.DownloadID}
		post := func(body updateRequest, code int) updateStatus {
			b, err := json.Marshal(body)
			require.NoError(t, err)
			return f.status(string(b), code)
		}
		for _, change := range []func(*updateRequest){
			func(r *updateRequest) { r.DownloadID = oldID },
			func(r *updateRequest) { r.SHA256 = "" },
			func(r *updateRequest) { r.Version = "" },
		} {
			invalid := req
			change(&invalid)
			require.Equal(t, "stale", post(invalid, http.StatusConflict).Error)
		}
		require.False(t, f.status("", http.StatusOK).Cancelling)
		require.True(t, post(req, http.StatusAccepted).Cancelling)
		select {
		case <-cancelled:
		case <-time.After(2 * time.Second):
			t.Fatal("stage did not observe cancellation")
		}
		require.True(t, post(req, http.StatusAccepted).Cancelling)
		require.Equal(t, "concurrent", f.status(get, http.StatusConflict).Error)
		unblock()
		want := "available"
		if outcome == nil {
			want = "ready"
		}
		result := f.waitFor(want)
		require.Empty(t, result.Error)
		require.Empty(t, result.DownloadID)
		require.False(t, result.Cancelling)
		require.Zero(t, result.Speed)
		require.Equal(t, "stale", post(req, http.StatusConflict).Error)
		oldID = s.DownloadID
	}
}

func TestDashboardUpdateSpeed(t *testing.T) {
	start := time.Now()
	s := updateStatus{Size: 10000}
	d := downloadTask{sampled: start}
	d.progress(&s, 100, start.Add(100*time.Millisecond))
	require.Zero(t, s.Speed)
	d.progress(&s, 500, start.Add(500*time.Millisecond))
	require.Equal(t, int64(1000), s.Speed)
	d.progress(&s, 2500, start.Add(1500*time.Millisecond))
	require.Equal(t, int64(2000), s.Speed)
	d.progress(&s, 10000, start.Add(1600*time.Millisecond))
	require.Zero(t, s.Speed)
}

func TestDashboardUpdateServiceDownload(t *testing.T) {
	f := newUpdateFixture(t, true)
	f.status(manualCheck, http.StatusOK)
	restart := updateAction("restart", f.release, true)
	require.Equal(t, "stale", f.status(restart, http.StatusConflict).Error)
	stage := f.u.stage
	resume := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(resume) })
	defer unblock()
	started := make(chan struct{})
	f.u.stage = func(ctx context.Context, product string, r update.Release, progress func(int64)) (string, error) {
		progress(1)
		close(started)
		<-resume
		if err := ctx.Err(); err != nil {
			return "", err
		}
		return stage(ctx, product, r, progress)
	}
	download := updateAction("download", f.release, false)
	ctx, cancel := context.WithCancel(t.Context())
	r := dashboardRequest("POST", updatePath, download, f.cookie)
	res := respond(f.h, r.WithContext(ctx))
	cancel() // Closing the tab does not cancel the service's job.
	require.Equal(t, http.StatusAccepted, res.Code)
	require.Empty(t, res.Header().Get("Content-Disposition"))
	require.Contains(t, res.Header().Get("Content-Type"), "application/json")
	require.Contains(t, res.Body.String(), `"state":"downloading"`)
	<-started
	for _, body := range []string{"", manualCheck, autoCheck} {
		s := f.status(body, http.StatusOK)
		require.Equal(t, "downloading", s.State)
		require.Equal(t, int64(1), s.Received)
		require.Empty(t, s.ArchivePath)
	}
	for _, body := range []string{download, restart} {
		require.Equal(t, "concurrent", f.status(body, http.StatusConflict).Error)
	}
	unblock()
	s := f.waitFor("ready")
	require.Equal(t, "/service/"+f.release.File, s.ArchivePath)
	require.Equal(t, f.release.Size, s.Received)
	f.u.checked = time.Time{}
	require.Equal(t, s, f.status(autoCheck, http.StatusOK))
	require.Equal(t, []string{"check", "download", "check"}, f.calls)
}

func TestDashboardUpdateDownloadRetry(t *testing.T) {
	for err, code := range map[error]string{update.ErrSave: "save", update.ErrChecksum: "checksum", update.ErrNetwork: "network"} {
		f := newUpdateFixture(t, true)
		f.status(manualCheck, http.StatusOK)
		f.fetchErr = err
		f.status(updateAction("download", f.release, false), http.StatusAccepted)
		s := f.waitFor("available")
		require.Equal(t, code, s.Error)
		require.Empty(t, s.ArchivePath)
		require.Zero(t, s.Received)
		f.fetchErr = nil
		require.Empty(t, f.ready().Error)
	}
}

func TestDashboardUpdateConfirmedRestartOnce(t *testing.T) {
	f := newUpdateFixture(t, true)
	f.ready()
	require.Equal(t, "disabled", f.status(updateAction("restart", f.release, false), http.StatusForbidden).Error)
	restart := updateAction("restart", f.release, true)
	w := httptest.NewRecorder()
	prepare := f.u.prepare
	f.u.prepare = func(ctx context.Context, product string, r update.Release) (func() error, error) {
		launch, err := prepare(ctx, product, r)
		return func() error {
			require.True(t, w.Flushed)
			require.Equal(t, http.StatusAccepted, w.Code)
			require.Contains(t, w.Body.String(), `"state":"restarting"`)
			return launch()
		}, err
	}
	f.h.ServeHTTP(w, dashboardRequest("POST", updatePath, restart, f.cookie))
	require.Equal(t, "concurrent", f.status(restart, http.StatusConflict).Error)
	f.u.checked = time.Time{}
	for _, body := range []string{"", manualCheck, autoCheck} {
		require.Equal(t, "restarting", f.status(body, http.StatusOK).State)
	}
	require.Equal(t, []string{"check", "download", "check", "install", "restart"}, f.calls)
}

func TestDashboardUpdateRevalidatesBeforeInstall(t *testing.T) {
	for _, change := range []func(*update.Release){
		func(r *update.Release) { r.Version = "0.73.0-ui.11" },
		func(r *update.Release) { r.SHA256 = strings.Repeat("a", 64) },
		func(r *update.Release) { r.File = "other.zip" },
		func(r *update.Release) { r.Size++ },
	} {
		f := newUpdateFixture(t, true)
		f.ready()
		restart := updateAction("restart", f.release, true)
		change(&f.release)
		res := f.status(restart, http.StatusConflict)
		require.Equal(t, "stale", res.Error)
		require.Equal(t, "idle", res.State)
		require.Empty(t, res.ArchivePath)
		require.True(t, f.u.checked.IsZero())
		require.Equal(t, []string{"check", "download", "check"}, f.calls)
	}
}

func TestDashboardUpdateInstallFailures(t *testing.T) {
	for _, tc := range []struct {
		check, install error
		code           int
		reason, state  string
	}{
		{update.ErrLimited, nil, http.StatusBadGateway, "limited", "ready"},
		{nil, update.ErrChecksum, http.StatusInternalServerError, "checksum", "available"},
		{nil, update.ErrSave, http.StatusInternalServerError, "save", "available"},
		{nil, update.ErrConfig, http.StatusInternalServerError, "config", "ready"},
		{nil, errors.New("private detail"), http.StatusInternalServerError, "install", "ready"},
	} {
		f := newUpdateFixture(t, true)
		f.ready()
		f.checkErr, f.installErr = tc.check, tc.install
		res := f.status(updateAction("restart", f.release, true), tc.code)
		require.Equal(t, tc.reason, res.Error)
		require.Equal(t, tc.state, res.State)
		require.NotContains(t, f.calls, "restart")
	}
}

func TestDashboardUpdateRestartFailureIsObservable(t *testing.T) {
	for err, code := range map[error]string{update.ErrRestart: "restart", update.ErrRollback: "rollback"} {
		f := newUpdateFixture(t, true)
		f.ready()
		f.u.prepare = func(context.Context, string, update.Release) (func() error, error) {
			return func() error { return err }, nil
		}
		f.status(updateAction("restart", f.release, true), http.StatusAccepted)
		require.Equal(t, code, f.waitFor("ready").Error)
	}
}

func TestDashboardUpdateCancelBeforeInstall(t *testing.T) {
	f := newUpdateFixture(t, true)
	f.ready()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	check := f.u.check
	f.u.check = func(ctx context.Context, product, goos, arch string) (update.Release, error) {
		r, err := check(ctx, product, goos, arch)
		cancel()
		return r, err
	}
	r := dashboardRequest("POST", updatePath, updateAction("restart", f.release, true), f.cookie)
	respond(f.h, r.WithContext(ctx))
	require.Equal(t, "ready", f.status("", http.StatusOK).State)
	require.Equal(t, []string{"check", "download", "check"}, f.calls)
}
