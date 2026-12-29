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
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/util/log"
	netpkg "github.com/fatedier/frp/pkg/util/net"
)

const dashboardLogin = `{"username":"operator","password":"example"}`

func testDashboard(cfg v1.WebServerConfig) http.Handler {
	return testDashboardWithLogs(cfg, nil)
}

func testDashboardWithLogs(cfg v1.WebServerConfig, history *log.History) http.Handler {
	s := &Server{
		router: mux.NewRouter(),
		assetsFS: http.FS(fstest.MapFS{
			"index.html":  {Data: []byte("dashboard")},
			"favicon.ico": {Data: []byte("icon")},
		}),
		authMiddleware: netpkg.NewHTTPAuthMiddleware(cfg.User, cfg.Password).Middleware,
	}
	s.registerDashboard(cfg, history)
	s.RouteRegister(func(helper *RouterRegisterHelper) {
		api := helper.Router.NewRoute().Subrouter()
		api.Use(helper.AuthMiddleware)
		api.HandleFunc("/api/reload", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})
	return s.router
}

func dashboardRequest(method, path, body string, cookie *http.Cookie) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("X-Frp-Dashboard", "1")
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	if cookie != nil {
		r.AddCookie(cookie)
	}
	return r
}

func respond(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestDashboardSession(t *testing.T) {
	h := testDashboard(v1.WebServerConfig{User: "operator", Password: "example", Port: 7400})
	status := respond(h, dashboardRequest("GET", "/api/session", "", nil))
	require.JSONEq(t, `{"required":true,"authenticated":false}`, status.Body.String())
	require.Equal(t, "no-store", status.Header().Get("Cache-Control"))
	failure := respond(h, dashboardRequest("POST", "/api/session", `{"username":"operator","password":"wrong"}`, nil))
	require.Equal(t, http.StatusUnauthorized, failure.Code)
	require.Empty(t, failure.Header().Get("WWW-Authenticate"))
	require.Empty(t, failure.Header().Get("Set-Cookie"))
	require.Empty(t, failure.Body.String())

	var cookie *http.Cookie
	for range 2 {
		login := respond(h, dashboardRequest("POST", "https://example.org/api/session", dashboardLogin, cookie))
		require.Equal(t, http.StatusNoContent, login.Code)
		require.Empty(t, login.Body.String())
		cookies := login.Result().Cookies()
		require.Len(t, cookies, 1)
		if cookie != nil {
			require.NotEqual(t, cookie.Value, cookies[0].Value)
			require.Equal(t, http.StatusUnauthorized, respond(h, dashboardRequest("GET", "/api/reload", "", cookie)).Code)
		}
		cookie = cookies[0]
		require.NotEmpty(t, cookie.Value)
		require.True(t, cookie.HttpOnly && cookie.Secure)
		require.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
		require.Equal(t, "/api/", cookie.Path)
		require.Equal(t, int(sessionLifetime.Seconds()), cookie.MaxAge)
		status = respond(h, dashboardRequest("GET", "/api/session", "", cookie))
		require.JSONEq(t, `{"required":true,"authenticated":true}`, status.Body.String())
		require.Equal(t, http.StatusNoContent, respond(h, dashboardRequest("GET", "/api/reload", "", cookie)).Code)
	}
	logout := respond(h, dashboardRequest("DELETE", "/api/session", "", cookie))
	require.Equal(t, http.StatusNoContent, logout.Code)
	require.Negative(t, logout.Result().Cookies()[0].MaxAge)
	r := dashboardRequest("GET", "/api/reload", "", cookie)
	r.SetBasicAuth("operator", "example")
	unauthorized := respond(h, r)
	require.Equal(t, http.StatusUnauthorized, unauthorized.Code)
	require.Empty(t, unauthorized.Header().Get("WWW-Authenticate"))
	r.Header.Del(dashboardHeader)
	require.Equal(t, http.StatusNoContent, respond(h, r).Code, "CLI Basic auth is independent of the session")
}

func TestDashboardBrowserChecks(t *testing.T) {
	h := testDashboard(v1.WebServerConfig{User: "operator", Password: "example"})
	login := dashboardRequest("POST", "/api/session", dashboardLogin, nil)
	login.Header.Set("Origin", "https://ui.example.org")
	require.Equal(t, http.StatusForbidden, respond(h, login).Code)
	login.Header.Set("Sec-Fetch-Site", "same-origin") // HTTPS terminating proxy rewrote Host
	login.Header.Set("Content-Type", "text/plain")
	require.Equal(t, http.StatusUnsupportedMediaType, respond(h, login).Code)
	login.Header.Set("Content-Type", "application/json")
	res := respond(h, login)
	require.Equal(t, http.StatusNoContent, res.Code)
	cookie := res.Result().Cookies()[0]
	require.True(t, cookie.Secure)
	for _, method := range []string{"POST", "DELETE"} {
		r := dashboardRequest(method, "/api/session", dashboardLogin, cookie)
		r.Header.Del(dashboardHeader)
		require.Equal(t, http.StatusForbidden, respond(h, r).Code)
	}
	r := dashboardRequest("GET", "/api/reload", "", cookie)
	r.Header.Set("Sec-Fetch-Site", "same-site")
	require.Equal(t, http.StatusForbidden, respond(h, r).Code)
	r.Header.Del("Sec-Fetch-Site")
	require.Equal(t, http.StatusNoContent, respond(h, r).Code)
	r.Header.Del(dashboardHeader)
	legacy := respond(h, r)
	require.Equal(t, http.StatusUnauthorized, legacy.Code)
	require.NotEmpty(t, legacy.Header().Get("WWW-Authenticate"))
	for _, body := range []string{dashboardLogin + "{}", dashboardLogin + strings.Repeat(" ", 16<<10)} {
		require.Equal(t, http.StatusBadRequest, respond(h, dashboardRequest("POST", "/api/session", body, nil)).Code)
	}
}

func TestDashboardAssetsAndOptionalAuth(t *testing.T) {
	cfg := v1.WebServerConfig{Password: "example", Port: 7400}
	embedded := testDashboard(cfg)
	cfg.AssetsDir = "private"
	custom := testDashboard(cfg)
	for path, code := range map[string]int{"/": 301, "/static/": 200, "/favicon.ico": 200} {
		r := httptest.NewRequest("GET", path, nil)
		require.Equal(t, code, respond(embedded, r).Code)
		require.Equal(t, http.StatusUnauthorized, respond(custom, r).Code)
		r.SetBasicAuth("", "example")
		require.Equal(t, code, respond(custom, r).Code)
	}
	login := respond(embedded, dashboardRequest("POST", "/api/session", `{"password":"example"}`, nil))
	require.Equal(t, http.StatusNoContent, login.Code)
	require.False(t, login.Result().Cookies()[0].Secure)
	other := testDashboard(v1.WebServerConfig{User: "operator", Port: 7500})
	second := respond(other, dashboardRequest("POST", "/api/session", `{"username":"operator"}`, nil))
	require.Equal(t, http.StatusNoContent, second.Code)
	require.NotEqual(t, login.Result().Cookies()[0].Name, second.Result().Cookies()[0].Name)
	open := testDashboard(v1.WebServerConfig{})
	status := respond(open, dashboardRequest("GET", "/api/session", "", nil))
	require.JSONEq(t, `{"required":false,"authenticated":true}`, status.Body.String())
	require.Equal(t, http.StatusNoContent, respond(open, dashboardRequest("GET", "/api/reload", "", nil)).Code)
	require.Equal(t, http.StatusNoContent, respond(open, httptest.NewRequest("GET", "/api/reload", nil)).Code)
}

func TestDashboardSessionLifetimeAndCapacity(t *testing.T) {
	a := &dashboardAuth{user: "operator", cookieName: "session", sessions: make(map[string]time.Time)}
	now := time.Now()
	a.replace(nil, "old", now.Add(-sessionLifetime))
	old := &http.Cookie{Name: a.cookieName, Value: "old"}
	require.False(t, a.authenticated(dashboardRequest("GET", "/api/session", "", old)))
	for i := range maxSessions + 1 {
		a.replace(nil, strconv.Itoa(i), now.Add(time.Duration(i)*time.Second))
	}
	require.Len(t, a.sessions, maxSessions)
	require.NotContains(t, a.sessions, "old")
	require.NotContains(t, a.sessions, "0")
	require.Contains(t, a.sessions, "1")
}

func TestDashboardLogsRequirePasswordAndSession(t *testing.T) {
	cfg := v1.WebServerConfig{User: "operator", Password: "example", Port: 7400}
	history := log.NewHistory()
	_, _ = history.Write([]byte("server started"))
	h := testDashboardWithLogs(cfg, history)
	const path = "/api/logs"
	require.Equal(t, http.StatusUnauthorized, respond(h, dashboardRequest("GET", path, "", nil)).Code)
	require.Equal(t, http.StatusForbidden, respond(testDashboardWithLogs(v1.WebServerConfig{}, history), dashboardRequest("GET", path, "", nil)).Code)
	login := respond(h, dashboardRequest("POST", "/api/session", dashboardLogin, nil))
	cookie := login.Result().Cookies()[0]
	cross := dashboardRequest("GET", path, "", cookie)
	cross.Header.Set("Origin", "https://other.example")
	require.Equal(t, http.StatusForbidden, respond(h, cross).Code)
	require.Equal(t, http.StatusBadRequest, respond(h, dashboardRequest("GET", path+"?file=log", "", cookie)).Code)
	read := func(url string) log.HistoryPage {
		t.Helper()
		r := respond(h, dashboardRequest("GET", url, "", cookie))
		require.Equal(t, http.StatusOK, r.Code)
		require.Equal(t, "no-store", r.Header().Get("Cache-Control"))
		var page log.HistoryPage
		require.NoError(t, json.Unmarshal(r.Body.Bytes(), &page))
		return page
	}
	first := read(path)
	require.Len(t, first.Entries, 1)
	require.Equal(t, "server started", first.Entries[0].Line)
	require.Empty(t, read(path+"?after="+first.Cursor).Entries)
	_, _ = history.Write([]byte("update"))
	next := read(path + "?after=" + first.Cursor)
	require.False(t, next.Reset)
	require.Len(t, next.Entries, 1)
	require.Equal(t, "update", next.Entries[0].Line)
	respond(h, dashboardRequest("DELETE", "/api/session", "", cookie))
	require.Equal(t, http.StatusUnauthorized, respond(h, dashboardRequest("GET", path, "", cookie)).Code)
	other := testDashboard(cfg)
	login = respond(other, dashboardRequest("POST", "/api/session", dashboardLogin, nil))
	require.Equal(t, http.StatusServiceUnavailable, respond(other, dashboardRequest("GET", path, "", login.Result().Cookies()[0])).Code)
}
