// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"runtime"
	"strconv"
	"sync"
	"time"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/update"
	"github.com/fatedier/frp/pkg/util/version"
)

// All download parameters are derived from the locally selected product and
// the last GitHub response. The browser can only confirm that exact selection.
type updateRequest struct {
	Action  string `json:"action"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
	Confirm bool   `json:"confirm"`
}

type updateStatus struct {
	Product     string `json:"product"`
	Platform    string `json:"platform"`
	Current     string `json:"current"`
	Latest      string `json:"latest,omitempty"`
	File        string `json:"file,omitempty"`
	SHA256      string `json:"sha256,omitempty"`
	Size        int64  `json:"size,omitempty"`
	State       string `json:"state"`
	AllowUpdate bool   `json:"allowUpdate"`
	Error       string `json:"error,omitempty"`
}

type dashboardUpdater struct {
	mu       sync.Mutex
	status   updateStatus
	release  update.Release
	checked  time.Time
	check    func(context.Context, string, string, string) (update.Release, error)
	download func(context.Context, update.Release) ([]byte, error)
	install  func(string, update.Release, []byte) error
}

func newDashboardUpdater(product string, allow bool) *dashboardUpdater {
	return &dashboardUpdater{
		status: updateStatus{Product: product, Platform: runtime.GOOS + "/" + runtime.GOARCH, Current: version.Full(), State: "idle", AllowUpdate: allow},
		check:  update.Check, download: update.Download, install: update.Install,
	}
}

func (s *Server) registerUpdates(cfg v1.WebServerConfig, u *dashboardUpdater) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cfg.Password == "" || r.Header.Get(dashboardHeader) != "1" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		u.serve(w, r)
	})
	s.router.Handle("/api/update", s.authMiddleware(handler)).Methods(http.MethodGet, http.MethodPost)
}

func updateError(err error) string {
	switch {
	case errors.Is(err, update.ErrLimited):
		return "limited"
	case errors.Is(err, update.ErrMissing):
		return "missing"
	case errors.Is(err, update.ErrUnsupported):
		return "unsupported"
	case errors.Is(err, update.ErrInvalid):
		return "invalid"
	case errors.Is(err, update.ErrChecksum):
		return "checksum"
	default:
		return "network"
	}
}

func (u *dashboardUpdater) refresh(ctx context.Context, automatic bool) {
	// Share the cache across browser tabs. Do not turn every page load into a
	// request to GitHub. A manual retry may bypass the automatic interval.
	interval := 15 * time.Second
	if automatic {
		interval = 12 * time.Hour
	}
	if u.status.State == "pending" || time.Since(u.checked) < interval {
		return
	}
	s := &u.status
	release, err := u.check(ctx, s.Product, runtime.GOOS, runtime.GOARCH)
	if ctx.Err() != nil {
		return
	}
	u.checked = time.Now()
	u.release = update.Release{}
	s.Latest, s.File, s.SHA256, s.Size = release.Version, "", "", 0
	s.Error = ""
	order, cmpErr := update.Compare(s.Latest, s.Current)
	switch {
	case err != nil && !errors.Is(err, update.ErrMissing):
		s.State, s.Error = "failed", updateError(err)
	case cmpErr != nil:
		s.State, s.Error = "failed", "invalid"
	case order < 0:
		s.State = "ahead"
	case order == 0:
		s.State = "current"
	case err != nil:
		s.State, s.Error = "failed", updateError(err)
	default:
		s.State = "available"
		u.release = release
		s.File, s.SHA256, s.Size = release.File, release.SHA256, release.Size
	}
}

func (u *dashboardUpdater) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	var req updateRequest
	if r.Method == http.MethodPost {
		media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if media != "application/json" {
			w.WriteHeader(http.StatusUnsupportedMediaType)
			return
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF || req.Action == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}
	if !u.mu.TryLock() {
		w.WriteHeader(http.StatusConflict)
		return
	}
	defer u.mu.Unlock()
	s := &u.status
	reply := func(code int, reason string) {
		snapshot := *s
		if reason != "" {
			snapshot.Error = reason
		}
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(snapshot)
	}
	switch req.Action {
	case "": // GET never initiates network activity.
	case "auto", "check":
		u.refresh(r.Context(), req.Action == "auto")
	case "download", "install":
		install := req.Action == "install"
		if install && (!s.AllowUpdate || !req.Confirm) {
			reply(http.StatusForbidden, "disabled")
			return
		}
		if s.State != "available" || req.Version != s.Latest || req.SHA256 != s.SHA256 || time.Since(u.checked) > 12*time.Hour {
			reply(http.StatusConflict, "stale")
			return
		}
		release := u.release
		// Reconfirm the stable tag and digest before changing a binary. A
		// withdrawn, replaced or superseded package must be confirmed again.
		if install {
			fresh, err := u.check(r.Context(), s.Product, runtime.GOOS, runtime.GOARCH)
			if err != nil {
				reply(http.StatusBadGateway, updateError(err))
				return
			}
			if fresh != release {
				u.checked = time.Time{}
				u.release = update.Release{}
				s.Latest, s.File, s.SHA256, s.Size = "", "", "", 0
				s.State = "idle"
				reply(http.StatusConflict, "stale")
				return
			}
		}
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(4 * time.Minute))
		data, err := u.download(r.Context(), release)
		if err != nil {
			reply(http.StatusBadGateway, updateError(err))
			return
		}
		if r.Context().Err() != nil {
			return
		}
		if !install {
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": s.File}))
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", strconv.Itoa(len(data)))
			_, _ = w.Write(data)
			return
		}
		if err = u.install(s.Product, release, data); err != nil {
			reply(http.StatusInternalServerError, "install")
			return
		}
		s.State = "pending"
	default:
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	reply(http.StatusOK, "")
}
