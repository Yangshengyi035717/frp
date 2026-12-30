// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package update

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRelaunchRestoresBackup(t *testing.T) {
	for _, changed := range []string{"", "backup", "replacement"} {
		t.Run("changed-"+changed, func(t *testing.T) {
			e := testExecutable(t, "frps", []byte("old"))
			staged := e.path + ".new"
			require.NoError(t, os.WriteFile(staged, []byte("new"), 0o700))
			require.NoError(t, e.replace(staged))
			installed := snapshot(e.path)
			err := e.relaunch(installed, func(path string) error {
				require.Equal(t, e.path, path)
				switch changed {
				case "backup":
					require.NoError(t, os.WriteFile(e.backup().path, []byte("other backup"), 0o700))
				case "replacement":
					require.NoError(t, os.WriteFile(path, []byte("other replacement"), 0o700))
				}
				return errors.New("launch refused")
			})
			if changed != "" {
				require.ErrorIs(t, err, ErrRollback)
				require.FileExists(t, e.backup().path)
				require.False(t, e.unchanged())
				return
			}
			require.ErrorIs(t, err, ErrRestart)
			require.True(t, e.unchanged())
			require.NoFileExists(t, e.backup().path)
		})
	}
}

// Run the real OS handoff only in a dedicated copy of the test process. An
// open listener has to be released before the new process can reclaim it.
func TestSelfRestart(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("unsupported update platform")
	}
	const marker = "FRP_TEST_SELF_RESTART"
	if os.Getenv(marker) != "1" {
		exe, err := os.Executable()
		require.NoError(t, err)
		ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, exe, "-test.run=^TestSelfRestart$")
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), marker+"=1")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
		require.FileExists(t, filepath.Join(cmd.Dir, "restarted"), "%s", out)
		return
	}
	require.NoError(t, WaitForParent())
	data, err := os.ReadFile("before")
	if errors.Is(err, os.ErrNotExist) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		defer listener.Close()
		before := fmt.Sprintf("%d %s", os.Getpid(), listener.Addr())
		require.NoError(t, os.WriteFile("before", []byte(before), 0o600))
		t.Fatalf("handoff unexpectedly returned: %v", startSelf(running.path))
	}
	require.NoError(t, err)
	pid, addr, ok := strings.Cut(string(data), " ")
	require.True(t, ok)
	require.Equal(t, runtime.GOOS == "linux", pid == strconv.Itoa(os.Getpid()))
	listener, err := net.Listen("tcp", addr)
	require.NoError(t, err)
	defer listener.Close()
	require.NoError(t, os.WriteFile("restarted", []byte("ok"), 0o600))
}
