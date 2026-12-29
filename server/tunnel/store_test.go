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
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStoreLifecycleAndPersistence(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "frps.toml")
	store, err := Open(configPath)
	require.NoError(t, err)
	require.True(t, store.Editable())
	require.False(t, store.Enabled())
	require.Empty(t, store.List())

	binding, key, err := store.Create("tcp", 24001)
	require.NoError(t, err)
	require.Len(t, binding.ID, 32)
	require.Len(t, key, 64)
	require.True(t, store.Enabled())
	require.Equal(t, 24001, mustResolve(t, store, binding.ID, key, "tcp"))
	require.Zero(t, mustResolve(t, store, binding.ID, key, "udp"))
	require.Zero(t, mustResolve(t, store, binding.ID, strings.Repeat("0", 64), "tcp"))
	require.Zero(t, mustResolve(t, store, strings.Repeat("0", 32), key, "tcp"))

	_, _, err = store.Create("udp", 24001)
	require.ErrorIs(t, err, ErrConflict)
	data, err := os.ReadFile(configPath + ".tunnels.json")
	require.NoError(t, err)
	require.NotContains(t, string(data), key)
	require.Contains(t, string(data), binding.ID)
	if runtime.GOOS != "windows" {
		require.Equal(t, os.FileMode(0o600), mustStat(t, configPath+".tunnels.json").Mode().Perm())
	}

	reopened, err := Open(configPath)
	require.NoError(t, err)
	require.True(t, reopened.Enabled())
	require.Equal(t, []Binding{binding}, reopened.List())
	require.Equal(t, 24001, mustResolve(t, reopened, binding.ID, key, "tcp"))
	require.NoError(t, reopened.Revoke(binding.ID))
	require.True(t, reopened.Enabled(), "revoking the final binding must not disable authentication")
	require.Empty(t, reopened.List())
	require.Zero(t, mustResolve(t, reopened, binding.ID, key, "tcp"))

	again, err := Open(configPath)
	require.NoError(t, err)
	require.True(t, again.Enabled())
	require.Empty(t, again.List())
}

func TestStoreRejectsCorruptionAndExternalEdits(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "frps.toml")
	storePath := configPath + ".tunnels.json"
	require.NoError(t, os.WriteFile(storePath, []byte(`{"tunnels":null}`), 0o600))
	_, err := Open(configPath)
	require.Error(t, err)

	require.NoError(t, os.Remove(storePath))
	store, err := Open(configPath)
	require.NoError(t, err)
	_, _, err = store.Create("tcp", 24001)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(storePath, []byte(`{"tunnels":[]}`), 0o600))
	_, _, err = store.Create("tcp", 24002)
	require.ErrorIs(t, err, ErrConflict)
	require.Len(t, store.List(), 1, "failed persistence must not mutate live state")
}

func TestStoreWithoutConfigFileIsDisabled(t *testing.T) {
	store, err := Open("")
	require.NoError(t, err)
	require.False(t, store.Editable())
	require.False(t, store.Enabled())
	_, _, err = store.Create("tcp", 24001)
	require.Error(t, err)
	require.Error(t, store.Revoke("missing"))
}

func mustResolve(t *testing.T, store *Store, id, key, protocol string) int {
	t.Helper()
	port, ok := store.Resolve(id, key, protocol)
	if !ok {
		return 0
	}
	return port
}

func mustStat(t *testing.T, path string) os.FileInfo {
	t.Helper()
	info, err := os.Stat(path)
	require.NoError(t, err)
	return info
}
