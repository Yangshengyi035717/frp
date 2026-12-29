// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package tunnel

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"maps"
	"net"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	v1 "github.com/fatedier/frp/pkg/config/v1"
)

var (
	ErrInvalidPolicy = errors.New("invalid tunnel protocol policy")
	label            = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	service          = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,63}$`)
	location         = regexp.MustCompile(`^/[A-Za-z0-9._~/-]*$`)
)

func validPolicy(types []string) bool {
	for i, p := range types {
		switch p {
		case "tcp", "udp", "http", "https", "tcpmux", "stcp", "sudp", "xtcp":
		default:
			return false
		}
		if slices.Contains(types[:i], p) {
			return false
		}
	}
	return true
}

func (b Binding) Valid() bool {
	if b.Type == "tcp" || b.Type == "udp" {
		return validBinding(b.Type, b.RemotePort) && b.Domain == "" && b.Path == "" && b.ServiceName == ""
	}
	if b.RemotePort != 0 {
		return false
	}
	switch b.Type {
	case "http", "https", "tcpmux":
		if len(b.Domain) > 253 || net.ParseIP(b.Domain) != nil || b.ServiceName != "" {
			return false
		}
		for _, part := range strings.Split(b.Domain, ".") {
			if !label.MatchString(part) {
				return false
			}
		}
		if b.Type != "http" {
			return b.Path == ""
		}
		if len(b.Path) > 256 || !location.MatchString(b.Path) || b.Path == "//" {
			return false
		}
		clean := path.Clean(b.Path)
		return b.Path == clean || b.Path == clean+"/"
	case "stcp", "sudp", "xtcp":
		return service.MatchString(b.ServiceName) && b.Domain == "" && b.Path == ""
	}
	return false
}

func (b Binding) resource() string {
	if b.RemotePort > 0 {
		return "port:" + strconv.Itoa(b.RemotePort)
	}
	if b.Domain != "" {
		return b.Type + ":" + b.Domain + b.Path
	}
	return "name:" + b.ServiceName
}

func (s *Store) conflict(b Binding) bool {
	for id, r := range s.byID {
		if id != b.ID && r.resource() == b.resource() {
			return true
		}
	}
	for id, r := range s.active {
		if id != b.ID && r.resource() == b.resource() {
			return true
		}
	}
	return false
}

// Lookup accepts an empty protocol for discovery only. Registration always
// supplies the concrete proxy type. Revocation and policy changes are live.
func (s *Store) Lookup(id, key, protocol string) (Binding, bool) {
	if s == nil || len(id) != 32 || len(key) != 64 {
		return Binding{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.byID[id]
	hash := sha256.Sum256([]byte(key))
	if subtle.ConstantTimeCompare(hash[:], r.KeyHash) != 1 || !ok || r.Disabled ||
		slices.Contains(s.disabled, r.Type) || (protocol != "" && protocol != r.Type) {
		return Binding{}, false
	}
	return r.Binding, true
}

func (s *Store) DisabledTypes() []string {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.disabled)
}

func (s *Store) SetDisabledTypes(types []string) error {
	if !s.Editable() || !validPolicy(types) {
		return ErrInvalidPolicy
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.byID == nil {
		return ErrConflict
	}
	before := s.disabled
	s.disabled = slices.Clone(types)
	if err := s.commit(s.byID); err != nil {
		s.disabled = before
		return err
	}
	return nil
}

func (s *Store) Update(b Binding) error {
	if !s.Editable() || !b.Valid() {
		return errInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.byID[b.ID]
	if !ok || old.Type != b.Type || s.conflict(b) {
		return ErrConflict
	}
	if _, active := s.active[b.ID]; active && old.resource() != b.resource() {
		return ErrConflict
	}
	old.Binding = b
	next := maps.Clone(s.byID)
	next[b.ID] = old
	return s.commit(next)
}

// Claim tracks named and shared-port bindings independently of numeric ports.
func (s *Store) Claim(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.byID[id]
	if _, active := s.active[id]; active || !ok || r.Disabled || slices.Contains(s.disabled, r.Type) {
		return false
	}
	s.active[id] = r.Binding
	return true
}

func (s *Store) Release(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.active, id)
}

func (s *Store) Active(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.active[id]
	return ok
}

// EntryPort is shared by every route using this listener, never allocated from allowPorts.
func (b Binding) EntryPort(cfg *v1.ServerConfig) int {
	switch b.Type {
	case "http":
		return cfg.VhostHTTPPort
	case "https":
		return cfg.VhostHTTPSPort
	case "tcpmux":
		return cfg.TCPMuxHTTPConnectPort
	}
	return 0
}
