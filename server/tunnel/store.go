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

package tunnel

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

var (
	ErrConflict = errors.New("tunnel binding conflict")
	errInvalid  = errors.New("invalid tunnel store")
)

// Binding is the public part of a tunnel. The key is returned only at creation.
type Binding struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	RemotePort  int    `json:"remotePort"`
	Domain      string `json:"domain,omitempty"`
	Path        string `json:"path,omitempty"`
	ServiceName string `json:"serviceName,omitempty"`
	Disabled    bool   `json:"disabled,omitempty"`
}

type record struct {
	Binding
	KeyHash []byte `json:"keyHash"`
}

type document struct {
	DisabledTypes []string `json:"disabledTypes,omitempty"`
	Tunnels       []record `json:"tunnels"`
}

type Store struct {
	disabled []string
	active   map[string]Binding
	path     string
	mu       sync.RWMutex
	revision [sha256.Size]byte
	byID     map[string]record // nil only before the first issue
}

// Open never treats a corrupt or unreadable store as an unconfigured server.
// A valid empty list still requires credentials after the last revocation.
func Open(configFile string) (*Store, error) {
	s := &Store{active: make(map[string]Binding)}
	if configFile == "" {
		return s, nil
	}
	path, err := filepath.Abs(configFile + ".tunnels.json")
	if err != nil {
		return nil, err
	}
	s.path = path
	data, err := readFile(path)
	if err != nil || data == nil {
		return s, err
	}
	var doc document
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&doc) != nil || decoder.Decode(new(any)) != io.EOF || doc.Tunnels == nil {
		return nil, errInvalid
	}
	s.byID = make(map[string]record, len(doc.Tunnels))
	if !validPolicy(doc.DisabledTypes) {
		return nil, errInvalid
	}
	s.disabled = doc.DisabledTypes
	used := map[string]bool{}
	for _, r := range doc.Tunnels {
		id, err := hex.DecodeString(r.ID)
		if err != nil || len(id) != 16 || len(r.KeyHash) != sha256.Size || !r.Valid() {
			return nil, errInvalid
		}
		if _, exists := s.byID[r.ID]; exists || used[r.resource()] {
			return nil, errInvalid
		}
		s.byID[r.ID] = r
		used[r.resource()] = true
	}
	s.revision = sha256.Sum256(data)
	return s, nil
}

func validBinding(protocol string, port int) bool {
	return (protocol == "tcp" || protocol == "udp") && port >= 1 && port <= 65535
}

func (s *Store) Editable() bool { return s != nil && s.path != "" }

func (s *Store) Enabled() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.byID != nil
}

// Resolve authenticates a binding. The caller enforces the current port policy.
func (s *Store) Resolve(id, key, protocol string) (int, bool) {
	b, ok := s.Lookup(id, key, protocol)
	return b.RemotePort, ok && b.RemotePort != 0
}

func (s *Store) List() []Binding {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Binding, 0, len(s.byID))
	for _, r := range s.byID {
		out = append(out, r.Binding)
	}
	slices.SortFunc(out, func(a, b Binding) int {
		if a.RemotePort != b.RemotePort {
			return a.RemotePort - b.RemotePort
		}
		return strings.Compare(a.resource(), b.resource())
	})
	return out
}

// Create commits one server-selected port. A numeric port is exclusive across protocols.
func (s *Store) Create(protocol string, port int) (Binding, string, error) {
	return s.Issue(Binding{Type: protocol, RemotePort: port})
}

func (s *Store) Issue(binding Binding) (Binding, string, error) {
	if !s.Editable() || !binding.Valid() || binding.ID != "" {
		return Binding{}, "", errInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conflict(binding) || slices.Contains(s.disabled, binding.Type) {
		return Binding{}, "", ErrConflict
	}
	var idBytes [16]byte
	var keyBytes [32]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return Binding{}, "", err
	}
	if _, err := rand.Read(keyBytes[:]); err != nil {
		return Binding{}, "", err
	}
	binding.ID = hex.EncodeToString(idBytes[:])
	if _, exists := s.byID[binding.ID]; exists {
		return Binding{}, "", ErrConflict
	}
	key := hex.EncodeToString(keyBytes[:])
	hash := sha256.Sum256([]byte(key))
	next := maps.Clone(s.byID)
	if next == nil {
		next = make(map[string]record)
	}
	next[binding.ID] = record{Binding: binding, KeyHash: hash[:]}
	if err := s.commit(next); err != nil {
		return Binding{}, "", err
	}
	return binding, key, nil
}

func (s *Store) Revoke(id string) error {
	if !s.Editable() {
		return errInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.byID[id]; !exists {
		return ErrConflict
	}
	next := maps.Clone(s.byID)
	delete(next, id)
	return s.commit(next)
}

func readFile(path string) ([]byte, error) {
	// Large enough for one entry per numeric port.
	const limit = 16 << 20
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > limit {
		return nil, errInvalid
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, errInvalid
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) == 0 || len(data) > limit {
		return nil, errInvalid
	}
	return data, nil
}

// commit runs under the write lock and publishes only after atomic replacement.
func (s *Store) commit(next map[string]record) error {
	doc := document{DisabledTypes: s.disabled, Tunnels: make([]record, 0, len(next))}
	for _, r := range next {
		doc.Tunnels = append(doc.Tunnels, r)
	}
	data, err := json.Marshal(doc)
	if len(data) > 16<<20 {
		return errInvalid
	}
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(s.path), ".frps-tunnels-*") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0o600); err == nil {
		_, err = f.Write(data)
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
	// Refuse to overwrite external edits, including a removed store.
	current, err := readFile(s.path)
	if err != nil {
		return err
	}
	if (current == nil) != (s.byID == nil) || current != nil && sha256.Sum256(current) != s.revision {
		return ErrConflict
	}
	if err := os.Rename(f.Name(), s.path); err != nil {
		return err
	}
	s.revision = sha256.Sum256(data)
	s.byID = next
	return nil
}
