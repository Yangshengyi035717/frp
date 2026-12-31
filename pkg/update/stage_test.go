// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package update

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func stageFixture(t *testing.T, product string) (executable, Release, string) {
	t.Helper()
	format, err := archiveFormat(product, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Skip("unsupported update platform")
	}
	name := product
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	e := testExecutable(t, name, []byte("current"))
	r := Release{Version: fixtureVersion, File: fmt.Sprintf(format, fixtureVersion), Size: 3, SHA256: fixtureHash, assetID: 42}
	return e, r, filepath.Join(filepath.Dir(e.path), r.File)
}

func TestStageAndReadArchive(t *testing.T) {
	for _, product := range []string{"frps", "frpc"} {
		t.Run(product, func(t *testing.T) {
			e, r, target := stageFixture(t, product)
			payload := strings.Repeat("abc", 45<<10)
			r.Size, r.SHA256 = int64(len(payload)), fmt.Sprintf("%x", sha256.Sum256([]byte(payload)))
			c := mockGitHub(t, githubReply{fixtureAsset, 302, fixtureCDN}, githubReply{fixtureCDN, 200, payload})
			var reports []int64
			path, err := c.stage(t.Context(), e, product, r, func(n int64) {
				require.NoFileExists(t, target, "the archive must stay private until verified")
				reports = append(reports, n)
			})
			require.NoError(t, err)
			require.Equal(t, target, path)
			require.True(t, filepath.IsAbs(path))
			require.True(t, e.unchanged())
			require.Greater(t, len(reports), 1)
			require.IsIncreasing(t, reports)
			require.Equal(t, r.Size, reports[len(reports)-1])
			data, err := e.readStaged(product, r)
			require.NoError(t, err)
			require.Equal(t, payload, string(data))

			// A second dashboard/process can reuse this archive without a request.
			cached := snapshot(path)
			var received int64
			path, err = c.stage(t.Context(), e, product, r, func(n int64) { received = n })
			require.NoError(t, err)
			require.Equal(t, r.Size, received)
			require.Equal(t, target, path)
			require.True(t, cached.unchanged())
			files, err := os.ReadDir(filepath.Dir(path))
			require.NoError(t, err)
			require.Len(t, files, 2)
		})
	}
}

func TestStageRejectsInvalidTargets(t *testing.T) {
	e, r, target := stageFixture(t, "frps")
	c := mockGitHub(t)
	// The test host is not the frps command, even with valid release metadata.
	_, err := Stage(t.Context(), "frps", r, nil)
	require.ErrorIs(t, err, ErrUnsupported)
	_, err = ReadStaged("frps", r)
	require.ErrorIs(t, err, ErrUnsupported)
	for _, change := range []func(*Release){
		func(v *Release) { v.assetID = 0 },
		func(v *Release) { v.File = "../" + v.File },
		func(v *Release) { v.Size = maxArchiveSize + 1 },
		func(v *Release) { v.SHA256 = "invalid" },
	} {
		bad := r
		change(&bad)
		_, err := c.stage(t.Context(), e, "frps", bad, nil)
		require.ErrorIs(t, err, ErrInvalid)
		_, err = e.readStaged("frps", bad)
		require.ErrorIs(t, err, ErrInvalid)
	}
	other := testExecutable(t, "wrong", []byte("current"))
	_, err = c.stage(t.Context(), other, "frps", r, nil)
	require.ErrorIs(t, err, ErrUnsupported)
	_, err = c.stage(t.Context(), e, "frpc", r, nil)
	require.Error(t, err)
	_, err = e.readStaged("frps", r)
	require.ErrorIs(t, err, ErrSave)
	require.NoFileExists(t, target)
}

func TestStageRechecksDiskBeforeInstall(t *testing.T) {
	e, r, target := stageFixture(t, "frps")
	require.Empty(t, e.cachedArchive("frps", r))
	require.NoFileExists(t, target)
	c := mockGitHub(t, githubReply{fixtureAsset, 200, "abc"})
	_, err := c.stage(t.Context(), e, "frps", r, nil)
	require.NoError(t, err)
	require.Equal(t, target, e.cachedArchive("frps", r))
	require.NoError(t, os.WriteFile(target, []byte("bad"), 0o600))
	require.Empty(t, e.cachedArchive("frps", r))
	data, err := e.readStaged("frps", r)
	require.ErrorIs(t, err, ErrChecksum)
	require.Nil(t, data)
	require.True(t, e.unchanged())
}

func TestStageFailureDoesNotPublish(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		want       error
	}{
		{"short", "ab", 200, ErrChecksum},
		{"long", "abcd", 200, ErrChecksum},
		{"checksum", "bad", 200, ErrChecksum},
		{"redirect", "https://example.org/", 302, ErrInvalid},
		{"network", "", 503, ErrNetwork},
		{"cancel", "abc", 200, context.Canceled},
		{"changed executable", "abc", 200, ErrSave},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, r, target := stageFixture(t, "frps")
			c := mockGitHub(t, githubReply{fixtureAsset, tc.status, tc.body})
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			path, err := c.stage(ctx, e, "frps", r, func(int64) {
				switch tc.name {
				case "cancel":
					cancel()
				case "changed executable":
					require.NoError(t, os.WriteFile(e.path, []byte("externally changed"), 0o700))
				}
			})
			require.ErrorIs(t, err, tc.want)
			require.Empty(t, path)
			require.NoFileExists(t, target)
			files, err := os.ReadDir(filepath.Dir(e.path))
			require.NoError(t, err)
			require.Len(t, files, 1, "temporary file left behind")
		})
	}
}

func TestStageNeverOverwritesExistingPaths(t *testing.T) {
	for _, contents := range []string{"abc", "bad", "longer"} {
		t.Run(contents, func(t *testing.T) {
			e, r, target := stageFixture(t, "frps")
			c := mockGitHub(t, githubReply{fixtureAsset, 200, "abc"})
			var concurrent executable
			_, err := c.stage(t.Context(), e, "frps", r, func(int64) {
				require.NoError(t, os.WriteFile(target, []byte(contents), 0o600))
				concurrent = snapshot(target)
			})
			if contents == "abc" {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, ErrSave)
				_, err = c.stage(t.Context(), e, "frps", r, nil)
				require.ErrorIs(t, err, ErrSave)
				data, err := e.readStaged("frps", r)
				require.ErrorIs(t, err, ErrChecksum)
				require.Nil(t, data)
			}
			require.True(t, concurrent.unchanged())
			data, err := os.ReadFile(target)
			require.NoError(t, err)
			require.Equal(t, contents, string(data))
		})
	}
	for _, kind := range []string{"symlink", "directory"} {
		t.Run(kind, func(t *testing.T) {
			e, r, target := stageFixture(t, "frps")
			if kind == "symlink" {
				file := filepath.Join(filepath.Dir(target), "other")
				require.NoError(t, os.WriteFile(file, []byte("abc"), 0o600))
				if err := os.Symlink(file, target); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			} else {
				require.NoError(t, os.Mkdir(target, 0o700))
			}
			_, err := mockGitHub(t).stage(t.Context(), e, "frps", r, nil)
			require.ErrorIs(t, err, ErrSave)
			_, err = e.readStaged("frps", r)
			require.ErrorIs(t, err, ErrSave)
		})
	}
}
