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
	"crypto/rand"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/util/log"
	netpkg "github.com/fatedier/frp/pkg/util/net"
	"github.com/fatedier/frp/pkg/util/util"
)

const (
	dashboardHeader = "X-Frp-Dashboard"
	sessionLifetime = 12 * time.Hour
	maxSessions     = 64
)

func (s *Server) registerDashboard(cfg v1.WebServerConfig, history *log.History) {
	// Only bundled UI files are public. A custom directory may contain
	// private files and must retain its original Basic authentication.
	view := s.router.NewRoute().Subrouter()
	if cfg.AssetsDir != "" {
		view.Use(s.authMiddleware)
	}
	files := http.FileServer(s.assetsFS)
	view.Handle("/favicon.ico", files).Methods(http.MethodGet)
	view.PathPrefix("/static/").Handler(netpkg.MakeHTTPGzipHandler(http.StripPrefix("/static/", files))).Methods(http.MethodGet)
	view.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/static/", http.StatusMovedPermanently)
	})

	auth := &dashboardAuth{
		user:       cfg.User,
		password:   cfg.Password,
		cookieName: "frp_session_" + strconv.Itoa(cfg.Port),
		sessions:   make(map[string]time.Time),
	}
	s.router.HandleFunc("/api/session", auth.session).Methods(http.MethodGet, http.MethodPost, http.MethodDelete)
	s.authMiddleware = auth.middleware(s.authMiddleware)
	// Keep polling outside the API access logger: reading logs must not generate logs.
	s.router.Handle("/api/logs", s.authMiddleware(auth.logs(history))).Methods(http.MethodGet)
}

func (a *dashboardAuth) logs(history *log.History) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.password == "" || r.Header.Get(dashboardHeader) != "1" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if history == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if len(r.URL.RawQuery) > 128 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		query := r.URL.Query()
		if len(query) != 0 && (len(query) != 1 || len(query["after"]) != 1) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_ = json.NewEncoder(w).Encode(history.Since(query.Get("after")))
	}
}

type dashboardAuth struct {
	user, password string
	cookieName     string
	origin         http.CrossOriginProtection

	mu       sync.Mutex
	sessions map[string]time.Time
}

func (a *dashboardAuth) required() bool {
	return a.user != "" || a.password != ""
}

func (a *dashboardAuth) sameOrigin(r *http.Request) bool {
	// Apply the standard library's unsafe-method checks even to GET, since
	// the legacy /api/reload endpoint changes state. The custom header also
	// forces a CORS preflight in browsers without Fetch Metadata support.
	return a.origin.Check(&http.Request{Method: http.MethodPost, Host: r.Host, Header: r.Header}) == nil
}

func (a *dashboardAuth) middleware(basic mux.MiddlewareFunc) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		legacy := basic(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			// Never use cached browser Basic credentials for the dashboard.
			// Unmarked SDK and CLI requests retain their existing challenge.
			marker := r.Header.Get(dashboardHeader)
			if marker == "" {
				legacy.ServeHTTP(w, r)
				return
			}
			if marker != "1" || !a.sameOrigin(r) {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if !a.authenticated(r) {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (a *dashboardAuth) authenticated(r *http.Request) bool {
	if !a.required() {
		return true
	}
	cookie, err := r.Cookie(a.cookieName)
	if err != nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sessions[cookie.Value].After(time.Now())
}

func (a *dashboardAuth) session(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !a.sameOrigin(r) || (r.Method != http.MethodGet && r.Header.Get(dashboardHeader) != "1") {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{
			"required":      a.required(),
			"authenticated": a.authenticated(r),
		})
	case http.MethodPost:
		if !a.required() {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || media != "application/json" {
			w.WriteHeader(http.StatusUnsupportedMediaType)
			return
		}
		var credentials struct{ Username, Password string }
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
		if err != nil || json.Unmarshal(body, &credentials) != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		userOK := util.ConstantTimeEqString(credentials.Username, a.user)
		passwordOK := util.ConstantTimeEqString(credentials.Password, a.password)
		if !userOK || !passwordOK {
			time.Sleep(authFailDelay)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		a.setSession(w, r, rand.Text())
	case http.MethodDelete:
		a.setSession(w, r, "")
	}
}

func (a *dashboardAuth) setSession(w http.ResponseWriter, r *http.Request, token string) {
	cookie := &http.Cookie{
		Name:     a.cookieName,
		Value:    token,
		Path:     "/api/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
		// A TLS-terminating proxy may deliver the browser's HTTPS Origin
		// over plain HTTP. Never rely on forwarded headers to relax security.
		Secure: r.TLS != nil || strings.HasPrefix(r.Header.Get("Origin"), "https://"),
	}
	if token != "" {
		cookie.MaxAge = int(sessionLifetime.Seconds())
	}
	previous, _ := r.Cookie(a.cookieName)
	a.replace(previous, token, time.Now())
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusNoContent)
}

// Revoke on logout and rotate on login. Prune on issuance so no background
// worker is needed, evicting the oldest live session only at capacity.
func (a *dashboardAuth) replace(previous *http.Cookie, token string, now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if previous != nil {
		delete(a.sessions, previous.Value)
	}
	if token == "" {
		return
	}
	var oldest string
	for id, expiry := range a.sessions {
		if !expiry.After(now) {
			delete(a.sessions, id)
		} else if oldest == "" || expiry.Before(a.sessions[oldest]) {
			oldest = id
		}
	}
	if len(a.sessions) >= maxSessions {
		delete(a.sessions, oldest)
	}
	a.sessions[token] = now.Add(sessionLifetime)
}
