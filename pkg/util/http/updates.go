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
	Received    int64  `json:"received,omitempty"`
	ArchivePath string `json:"archivePath,omitempty"`
	State       string `json:"state"`
	AllowUpdate bool   `json:"allowUpdate"`
	Error       string `json:"error,omitempty"`
}

type dashboardUpdater struct {
	mu      sync.Mutex
	status  updateStatus
	release update.Release
	checked time.Time
	check   func(context.Context, string, string, string) (update.Release, error)
	stage   func(context.Context, string, update.Release, func(int64)) (string, error)
	prepare func(context.Context, string, update.Release) (func() error, error)
}

func newDashboardUpdater(product string, allow bool) *dashboardUpdater {
	return &dashboardUpdater{
		status: updateStatus{Product: product, Platform: runtime.GOOS + "/" + runtime.GOARCH, Current: version.Full(), State: "idle", AllowUpdate: allow},
		check:  update.Check, stage: update.Stage, prepare: update.PrepareRestart,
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
	case errors.Is(err, update.ErrSave):
		return "save"
	case errors.Is(err, update.ErrConfig):
		return "config"
	case errors.Is(err, update.ErrRestart):
		return "restart"
	case errors.Is(err, update.ErrRollback):
		return "rollback"
	case errors.Is(err, update.ErrNetwork), errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return "network"
	default:
		return "install"
	}
}

func (u *dashboardUpdater) refresh(ctx context.Context, automatic bool) {
	// Share the cache across browser tabs. Do not turn every page load into a
	// request to GitHub. A manual retry may bypass the automatic interval.
	interval := 15 * time.Second
	if automatic {
		interval = 12 * time.Hour
	}
	if u.status.State == "downloading" || u.status.State == "restarting" || u.status.Error == "rollback" || time.Since(u.checked) < interval {
		return
	}
	s := &u.status
	release, err := u.check(ctx, s.Product, runtime.GOOS, runtime.GOARCH)
	if ctx.Err() != nil {
		return
	}
	u.checked = time.Now()
	if err == nil && s.State == "ready" && u.release == release {
		s.Error = ""
		return
	}
	u.release = update.Release{}
	s.Received, s.ArchivePath = 0, ""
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
	if r.Method == http.MethodGet {
		u.mu.Lock()
	} else if !u.mu.TryLock() {
		w.WriteHeader(http.StatusConflict)
		return
	}
	code, reason, restart := u.action(r.Context(), req)
	snapshot := u.status
	u.mu.Unlock()
	if reason != "" {
		snapshot.Error = reason
	}
	// Send the complete acknowledgment before the OS closes the old sockets.
	data, _ := json.Marshal(snapshot)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(code)
	_, _ = w.Write(data)
	if restart != nil {
		_ = http.NewResponseController(w).Flush()
		if err := restart(); err != nil {
			u.mu.Lock()
			u.status.State, u.status.Error = "ready", updateError(err)
			u.mu.Unlock()
		}
	}
}

// action runs with mu held. Only the authenticated, explicitly confirmed
// restart can change the installed program; it never fetches a second archive.
func (u *dashboardUpdater) action(ctx context.Context, req updateRequest) (int, string, func() error) {
	s := &u.status
	switch req.Action {
	case "": // GET only reads the current snapshot.
	case "auto", "check":
		u.refresh(ctx, req.Action == "auto")
	case "download", "restart":
		if !s.AllowUpdate || (req.Action == "restart" && !req.Confirm) {
			return http.StatusForbidden, "disabled", nil
		}
		if s.Error == "rollback" {
			return http.StatusConflict, s.Error, nil
		}
		if s.State == "downloading" || s.State == "restarting" {
			return http.StatusConflict, "concurrent", nil
		}
		if req.Version != s.Latest || req.SHA256 != s.SHA256 || s.SHA256 == "" || ctx.Err() != nil {
			return http.StatusConflict, "stale", nil
		}
		if req.Action == "restart" {
			if s.State != "ready" {
				return http.StatusConflict, "stale", nil
			}
			return u.prepareRestart(ctx)
		}
		if s.State != "available" || time.Since(u.checked) > 12*time.Hour {
			return http.StatusConflict, "stale", nil
		}
		s.State, s.Received, s.Error = "downloading", 0, ""
		go u.download(s.Product, u.release)
		return http.StatusAccepted, "", nil
	default:
		return http.StatusBadRequest, "invalid", nil
	}
	return http.StatusOK, "", nil
}

func (u *dashboardUpdater) download(product string, release update.Release) {
	// The transfer belongs to the service, not to a particular browser tab.
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	path, err := u.stage(ctx, product, release, func(received int64) {
		u.mu.Lock()
		u.status.Received = received
		u.mu.Unlock()
	})
	u.mu.Lock()
	defer u.mu.Unlock()
	s := &u.status
	if err != nil {
		s.State, s.Received, s.Error = "available", 0, updateError(err)
		return
	}
	s.State, s.ArchivePath, s.Received = "ready", path, release.Size
}

func (u *dashboardUpdater) prepareRestart(ctx context.Context) (int, string, func() error) {
	s := &u.status
	// A withdrawn, replaced or superseded release must be selected again.
	fresh, err := u.check(ctx, s.Product, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return http.StatusBadGateway, updateError(err), nil
	}
	if fresh != u.release {
		u.checked, u.release = time.Time{}, update.Release{}
		s.Latest, s.File, s.SHA256, s.Size = "", "", "", 0
		s.State, s.ArchivePath, s.Received, s.Error = "idle", "", 0, ""
		return http.StatusConflict, "stale", nil
	}
	if ctx.Err() != nil {
		return http.StatusConflict, "stale", nil
	}
	restart, err := u.prepare(ctx, s.Product, fresh)
	if err != nil {
		reason := updateError(err)
		switch reason {
		case "save", "checksum", "invalid":
			s.State, s.ArchivePath, s.Received = "available", "", 0
		case "rollback":
			s.Error = reason
		}
		return http.StatusInternalServerError, reason, nil
	}
	s.State, s.Error = "restarting", ""
	return http.StatusAccepted, "", restart
}
