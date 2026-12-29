// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package tunnel

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTunnelBindingsPersistAndEnforcePolicy(t *testing.T) {
	file := filepath.Join(t.TempDir(), "frps.toml")
	s, err := Open(file)
	require.NoError(t, err)
	for _, b := range []Binding{
		{Type: "tcp", RemotePort: 7102}, {Type: "udp", RemotePort: 7103},
		{Type: "http", Domain: "site.example", Path: "/"}, {Type: "http", Domain: "site.example", Path: "/app"},
		{Type: "https", Domain: "site.example"}, {Type: "tcpmux", Domain: "site.example"},
		{Type: "stcp", ServiceName: "dev"}, {Type: "sudp", ServiceName: "game"}, {Type: "xtcp", ServiceName: "media"},
	} {
		bound, key, err := s.Issue(b)
		require.NoError(t, err)
		_, _, err = s.Issue(b)
		require.ErrorIs(t, err, ErrConflict)
		data, err := os.ReadFile(file + ".tunnels.json")
		require.NoError(t, err)
		require.NotContains(t, string(data), key)
		s, err = Open(file)
		require.NoError(t, err)
		got, ok := s.Lookup(bound.ID, key, "")
		require.True(t, ok)
		require.Equal(t, bound, got)
		_, ok = s.Lookup(bound.ID, key, "other")
		require.False(t, ok)
		bound.Disabled = true
		require.NoError(t, s.Update(bound))
		_, ok = s.Lookup(bound.ID, key, b.Type)
		require.False(t, ok)
		bound.Disabled = false
		require.NoError(t, s.Update(bound))
		require.NoError(t, s.SetDisabledTypes([]string{b.Type}))
		s, err = Open(file)
		require.NoError(t, err)
		_, ok = s.Lookup(bound.ID, key, "")
		require.False(t, ok)
		require.NoError(t, s.SetDisabledTypes([]string{}))
		_, ok = s.Lookup(bound.ID, key, b.Type)
		require.True(t, ok)
	}
	require.ErrorIs(t, s.SetDisabledTypes([]string{"smtp"}), ErrInvalidPolicy)
	require.ErrorIs(t, s.SetDisabledTypes([]string{"http", "http"}), ErrInvalidPolicy)
}

func TestTunnelClaimSurvivesRevokeUntilClose(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "frps.toml"))
	require.NoError(t, err)
	b := Binding{Type: "http", Domain: "www.example", Path: "/blog"}
	r, _, err := s.Issue(b)
	require.NoError(t, err)
	require.True(t, s.Claim(r.ID))
	require.False(t, s.Claim(r.ID))
	r.Path = "/other"
	require.ErrorIs(t, s.Update(r), ErrConflict)
	require.NoError(t, s.Revoke(r.ID))
	_, _, err = s.Issue(b)
	require.ErrorIs(t, err, ErrConflict)
	s.Release(r.ID)
	_, _, err = s.Issue(b)
	require.NoError(t, err)
}

func TestTunnelInvalidRoutes(t *testing.T) {
	for _, b := range []Binding{
		{Type: "https", Domain: "-host"}, {Type: "http", Domain: "a.example", Path: "/x/../"},
		{Type: "http", Domain: "a.example", Path: "//"}, {Type: "http", Domain: "a.example", Path: "/x?query"},
		{Type: "tcpmux", Domain: "bad host"}, {Type: "https", Domain: "192.0.2.2"},
		{Type: "udp", RemotePort: 7777, Domain: "host"}, {Type: "sudp", ServiceName: "/private"},
		{Type: "xtcp", ServiceName: "secret", RemotePort: 2222}, {Type: "stcp"},
	} {
		require.False(t, b.Valid(), "%+v", b)
	}
}
