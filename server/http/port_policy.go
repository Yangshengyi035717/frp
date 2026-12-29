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
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/fatedier/frp/pkg/config"
	"github.com/fatedier/frp/pkg/config/types"
	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/config/v1/validation"
	httppkg "github.com/fatedier/frp/pkg/util/http"
)

// PortPolicy connects the dashboard to the live TCP and UDP port managers.
type PortPolicy interface {
	CurrentPortPolicy() ([]types.PortsRange, bool)
	ApplyPortPolicy(allowed []types.PortsRange, autoOnly bool)
}

func (c *Controller) currentPortPolicy() ([]types.PortsRange, bool) {
	if c.PortPolicy != nil {
		return c.PortPolicy.CurrentPortPolicy()
	}
	return c.serverCfg.AllowPorts, c.serverCfg.AutoAssignPortsOnly
}

type portPolicyView struct {
	AllowPortsStr             string `json:"allowPortsStr"`
	AutoAssignPortsOnly       bool   `json:"autoAssignPortsOnly"`
	ActiveAllowPortsStr       string `json:"activeAllowPortsStr"`
	ActiveAutoAssignPortsOnly bool   `json:"activeAutoAssignPortsOnly"`
	HotReload                 bool   `json:"hotReload"`
	Editable                  bool   `json:"editable"`
	ReadOnlyReason            string `json:"readOnlyReason,omitempty"`
	Revision                  string `json:"revision"`
	PendingRestart            bool   `json:"pendingRestart"`
}

type portPolicyChange struct {
	AllowPortsStr       string `json:"allowPortsStr"`
	AutoAssignPortsOnly *bool  `json:"autoAssignPortsOnly"`
	Revision            string `json:"revision"`
}

// NewPortPolicyHandler retains file-only editing for callers without live managers.
func NewPortPolicyHandler(cfg *v1.ServerConfig, configFile string) httppkg.APIHandler {
	return NewController(cfg, nil, nil).PortPolicyHandler(configFile)
}

// PortPolicyHandler serializes dashboard reads and writes to the startup file.
func (c *Controller) PortPolicyHandler(configFile string) httppkg.APIHandler {
	var path string
	readOnlyReason := "config"
	if c.serverCfg.WebServer.Password == "" {
		readOnlyReason = "auth"
	} else if c.serverCfg.WebServer.AssetsDir == "" && strings.EqualFold(filepath.Ext(configFile), ".toml") {
		path, _ = filepath.Abs(configFile)
	}
	active := func() portPolicyView {
		ports, autoOnly := c.currentPortPolicy()
		ranges := types.PortsRangeSlice(ports).String()
		return portPolicyView{
			AllowPortsStr:             ranges,
			AutoAssignPortsOnly:       autoOnly,
			ActiveAllowPortsStr:       ranges,
			ActiveAutoAssignPortsOnly: autoOnly,
			HotReload:                 c.PortPolicy != nil,
		}
	}
	// The revision covers external edits without exposing a digest of credentials.
	secret := []byte(rand.Text())
	view := func(data []byte, ports []types.PortsRange, autoOnly bool) portPolicyView {
		mac := hmac.New(sha256.New, secret)
		mac.Write(data)
		v := active()
		v.AllowPortsStr = types.PortsRangeSlice(ports).String()
		v.AutoAssignPortsOnly = autoOnly
		v.Editable = true
		v.Revision = hex.EncodeToString(mac.Sum(nil))
		// For older dashboards the pending flag still means file and runtime differ.
		v.PendingRestart = v.AllowPortsStr != v.ActiveAllowPortsStr || autoOnly != v.ActiveAutoAssignPortsOnly
		return v
	}
	var mu sync.Mutex
	return func(ctx *httppkg.Context) (any, error) {
		ctx.Resp.Header().Set("Cache-Control", "no-store")
		editing := ctx.Req.Method == http.MethodPost
		disabled := func() (any, error) {
			if editing {
				return nil, httppkg.NewError(http.StatusForbidden, "port policy is read-only")
			}
			v := active()
			v.ReadOnlyReason = readOnlyReason
			return v, nil
		}
		if path == "" {
			return disabled()
		}
		var change portPolicyChange
		var ports []types.PortsRange
		if editing {
			// Use the same-origin session path, never cached browser Basic credentials.
			if ctx.Req.Header.Get("X-Frp-Dashboard") != "1" {
				return disabled()
			}
			media, _, _ := mime.ParseMediaType(ctx.Req.Header.Get("Content-Type"))
			decoder := json.NewDecoder(http.MaxBytesReader(ctx.Resp, ctx.Req.Body, 16<<10))
			decoder.DisallowUnknownFields()
			if media != "application/json" || decoder.Decode(&change) != nil || decoder.Decode(new(any)) != io.EOF ||
				change.AutoAssignPortsOnly == nil || change.Revision == "" {
				return nil, httppkg.NewError(http.StatusBadRequest, "invalid port policy request")
			}
			ports = parseDashboardPorts(change.AllowPortsStr)
			if ports == nil {
				return nil, httppkg.NewError(http.StatusBadRequest, "invalid or overlapping port ranges")
			}
		}

		mu.Lock()
		defer mu.Unlock()
		info, data, err := readPolicyFile(path)
		if err != nil {
			return disabled()
		}
		saved, autoOnly, err := config.ReadServerPortsTOML(data)
		if err != nil {
			return disabled()
		}
		current := view(data, saved, autoOnly)
		if !editing {
			return current, nil
		}
		if current.Revision != change.Revision {
			return nil, errPolicyChanged
		}
		next, err := config.EditServerPortsTOML(data, ports, *change.AutoAssignPortsOnly)
		if err != nil {
			return disabled()
		}
		if err = replacePolicyFile(path, info, data, next); err != nil {
			if errors.Is(err, errPolicyChanged) {
				return nil, errPolicyChanged
			}
			return nil, httppkg.NewError(http.StatusInternalServerError, "could not save port policy")
		}
		// Only publish after the atomic replacement succeeds. No file I/O is done
		// while holding the registration lock.
		if c.PortPolicy != nil {
			c.PortPolicy.ApplyPortPolicy(ports, *change.AutoAssignPortsOnly)
		}
		return view(next, ports, *change.AutoAssignPortsOnly), nil
	}
}

var portPart = regexp.MustCompile(`^[0-9]{1,5}([[:space:]]*-[[:space:]]*[0-9]{1,5})?$`)

func parseDashboardPorts(raw string) []types.PortsRange {
	if strings.Count(raw, ",") >= 256 {
		return nil
	}
	for part := range strings.SplitSeq(raw, ",") {
		if !portPart.MatchString(strings.TrimSpace(part)) {
			return nil
		}
	}
	ports, err := types.NewPortsRangeSliceFromString(raw)
	// Saving an empty list would silently lift all restrictions in manual mode.
	if err != nil || validation.ValidateServerPortPolicy(&v1.ServerConfig{AllowPorts: ports, AutoAssignPortsOnly: true}) != nil {
		return nil
	}
	var taken [65536]bool
	for _, p := range ports {
		lo, hi := p.Start, p.End
		if p.Single != 0 {
			lo, hi = p.Single, p.Single
		}
		for n := lo; n <= hi; n++ {
			if taken[n] {
				return nil
			}
			taken[n] = true
		}
	}
	return ports
}

var errPolicyChanged = httppkg.NewError(http.StatusConflict, "configuration changed; reload before saving")

func readPolicyFile(path string) (os.FileInfo, []byte, error) {
	const limit = 2 << 20
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o222 == 0 || info.Size() > limit {
		return nil, nil, os.ErrPermission
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, nil, errPolicyChanged
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit {
		return nil, nil, os.ErrInvalid
	}
	return info, data, nil
}

// Write next to the original, then replace it only if it is still the file
// inspected above. Never truncate the active configuration on a failed write.
func replacePolicyFile(path string, info os.FileInfo, original, next []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".frps-ports-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(next); err == nil {
		err = f.Chmod(info.Mode().Perm())
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	latest, data, err := readPolicyFile(path)
	if err != nil || !os.SameFile(info, latest) || info.Mode() != latest.Mode() || !bytes.Equal(original, data) {
		return errPolicyChanged
	}
	return os.Rename(f.Name(), path)
}
