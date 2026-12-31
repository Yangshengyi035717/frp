// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package http

import (
	"context"
	"crypto/rand"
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
	Action     string `json:"action"`
	Version    string `json:"version"`
	SHA256     string `json:"sha256"`
	Confirm    bool   `json:"confirm"`
	DownloadID string `json:"downloadId"`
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
	Speed       int64  `json:"speed,omitempty"`
	DownloadID  string `json:"downloadId,omitempty"`
	Cancelling  bool   `json:"cancelling,omitempty"`
	ArchivePath string `json:"archivePath,omitempty"`
	State       string `json:"state"`
	AllowUpdate bool   `json:"allowUpdate"`
	Error       string `json:"error,omitempty"`
}

type dashboardUpdater struct {
	mu       sync.Mutex
	checking bool
	transfer *downloadTask
	status   updateStatus
	release  update.Release
	checked  time.Time
	check    func(context.Context, string, string, string) (update.Release, error)
	stage    func(context.Context, string, update.Release, func(int64)) (string, error)
	cached   func(string, update.Release) string
	prepare  func(context.Context, string, update.Release) (func() error, error)
}

func newDashboardUpdater(product string, allow bool) *dashboardUpdater {
	return &dashboardUpdater{
		status: updateStatus{Product: product, Platform: runtime.GOOS + "/" + runtime.GOARCH, Current: version.Full(), State: "idle", AllowUpdate: allow},
		check:  update.Check, stage: update.Stage, cached: update.CachedArchive, prepare: update.PrepareRestart,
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
	// Keep the last snapshot readable while GitHub or local storage is slow.
	previous := u.status
	u.checking = true
	u.mu.Unlock()
	release, err := u.check(ctx, previous.Product, runtime.GOOS, runtime.GOARCH)
	order, cmpErr := update.Compare(release.Version, previous.Current)
	var path string
	if err == nil && cmpErr == nil && order > 0 && previous.AllowUpdate && ctx.Err() == nil {
		path = u.cached(previous.Product, release)
	}
	u.mu.Lock()
	u.checking = false
	if ctx.Err() != nil {
		return
	}
	s := &u.status
	u.checked = time.Now()
	// A transient failure is not a withdrawal. A restart still requires a
	// fresh matching release and another on-disk integrity check.
	if previous.State == "ready" && (errors.Is(err, update.ErrNetwork) || errors.Is(err, update.ErrLimited)) {
		s.Error = updateError(err)
		return
	}
	u.release = update.Release{}
	s.Received, s.ArchivePath = 0, ""
	s.Latest, s.File, s.SHA256, s.Size = release.Version, "", "", 0
	s.Error = ""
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
		if path != "" {
			s.State, s.ArchivePath, s.Received = "ready", path, release.Size
		}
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
	u.mu.Lock()
	code, reason, restart := u.action(r.Context(), req)
	snapshot := u.status
	if u.transfer != nil && time.Since(u.transfer.sampled) > 3*time.Second {
		snapshot.Speed = 0
	}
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

// action enters and returns with mu held. The slow checks below release it
// during I/O and reserve the operation with checking or restarting instead.
func (u *dashboardUpdater) action(ctx context.Context, req updateRequest) (int, string, func() error) {
	s := &u.status
	if req.Action != "" && u.checking {
		return http.StatusConflict, "concurrent", nil
	}
	switch req.Action {
	case "": // GET only reads the current snapshot.
	case "auto", "check":
		u.refresh(ctx, req.Action == "auto")
	case "download", "restart", "cancel":
		if !s.AllowUpdate || (req.Action == "restart" && !req.Confirm) {
			return http.StatusForbidden, "disabled", nil
		}
		if s.Error == "rollback" {
			return http.StatusConflict, s.Error, nil
		}
		if req.Action == "cancel" {
			// A late request from another tab must not cancel a retry, even
			// if it happens to be downloading the same release.
			if u.transfer == nil || req.DownloadID != s.DownloadID || req.Version != s.Latest || req.SHA256 != s.SHA256 || ctx.Err() != nil {
				return http.StatusConflict, "stale", nil
			}
			s.Cancelling, s.Speed = true, 0
			u.transfer.cancel()
			return http.StatusAccepted, "", nil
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
		// Closing a browser tab never cancels a service-owned transfer.
		downloadCtx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		u.transfer = &downloadTask{cancel: cancel, sampled: time.Now()}
		s.State, s.Received, s.Error, s.DownloadID = "downloading", 0, "", rand.Text()
		go u.download(downloadCtx, s.Product, u.release)
		return http.StatusAccepted, "", nil
	default:
		return http.StatusBadRequest, "invalid", nil
	}
	return http.StatusOK, "", nil
}

type downloadTask struct {
	cancel  context.CancelFunc
	sampled time.Time
	bytes   int64
}

// Use a recent interval, not the lifetime average. Clients reading the
// snapshot at different frequencies should all see the same transfer rate.
func (d *downloadTask) progress(s *updateStatus, received int64, now time.Time) {
	if s.Cancelling {
		return
	}
	s.Received = received
	if received == s.Size {
		s.Speed = 0
	} else if elapsed := now.Sub(d.sampled); elapsed >= 500*time.Millisecond {
		s.Speed = int64(float64(received-d.bytes) / elapsed.Seconds())
		d.sampled, d.bytes = now, received
	}
}

func (u *dashboardUpdater) download(ctx context.Context, product string, release update.Release) {
	path, err := u.stage(ctx, product, release, func(received int64) {
		u.mu.Lock()
		u.transfer.progress(&u.status, received, time.Now())
		u.mu.Unlock()
	})
	u.mu.Lock()
	defer u.mu.Unlock()
	s := &u.status
	// Keep ownership until staging and temporary-file cleanup have finished.
	u.transfer.cancel()
	u.transfer = nil
	cancelled := s.Cancelling
	s.Cancelling, s.DownloadID, s.Speed = false, "", 0
	if err != nil {
		s.State, s.Received, s.Error = "available", 0, updateError(err)
		if cancelled && (errors.Is(err, context.Canceled) || errors.Is(err, update.ErrNetwork)) {
			s.Error = ""
		}
		return
	}
	// Publication won the race with cancellation. Keep the verified package.
	s.State, s.ArchivePath, s.Received = "ready", path, release.Size
}

func (u *dashboardUpdater) prepareRestart(ctx context.Context) (int, string, func() error) {
	s := &u.status
	// A withdrawn, replaced or superseded release must be selected again.
	product, release := s.Product, u.release
	s.State, s.Error = "restarting", ""
	u.mu.Unlock()
	fresh, err := u.check(ctx, product, runtime.GOOS, runtime.GOARCH)
	var restart func() error
	var prepareErr error
	if err == nil && fresh == release && ctx.Err() == nil {
		restart, prepareErr = u.prepare(ctx, product, fresh)
	}
	u.mu.Lock()
	if restart != nil && prepareErr == nil {
		return http.StatusAccepted, "", restart
	}
	s.State = "ready"
	if err != nil {
		s.Error = updateError(err)
		return http.StatusBadGateway, s.Error, nil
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
	s.Error = updateError(prepareErr)
	switch s.Error {
	case "save", "checksum", "invalid":
		s.State, s.ArchivePath, s.Received = "available", "", 0
	}
	return http.StatusInternalServerError, s.Error, nil
}
