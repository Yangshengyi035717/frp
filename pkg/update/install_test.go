// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/pkg/util/version"
)

type archiveEntry struct {
	name string
	data []byte
	link bool
}

func testArchive(t *testing.T, file string, entries ...archiveEntry) []byte {
	t.Helper()
	var out bytes.Buffer
	if strings.HasSuffix(file, ".zip") {
		z := zip.NewWriter(&out)
		for _, e := range entries {
			h := &zip.FileHeader{Name: e.name}
			if e.link {
				h.SetMode(os.ModeSymlink)
			}
			w, err := z.CreateHeader(h)
			require.NoError(t, err)
			_, err = w.Write(e.data)
			require.NoError(t, err)
		}
		require.NoError(t, z.Close())
	} else {
		gz := gzip.NewWriter(&out)
		tw := tar.NewWriter(gz)
		for _, e := range entries {
			h := &tar.Header{Name: e.name, Typeflag: tar.TypeReg, Size: int64(len(e.data))}
			if e.link {
				h.Typeflag, h.Linkname, h.Size = tar.TypeSymlink, "elsewhere", 0
			}
			require.NoError(t, tw.WriteHeader(h))
			if !e.link {
				_, err := tw.Write(e.data)
				require.NoError(t, err)
			}
		}
		require.NoError(t, tw.Close())
		require.NoError(t, gz.Close())
	}
	return out.Bytes()
}

func TestExtractProgram(t *testing.T) {
	for _, tc := range []struct{ dir, suffix, name string }{
		{"frp_0.73.0-ui.10_windows_amd64", ".zip", "frpc.exe"},
		{"frps_0.73.0-ui.10_linux_amd64", ".tar.gz", "frps"},
	} {
		t.Run(tc.suffix, func(t *testing.T) {
			file := tc.dir + tc.suffix
			target := archiveEntry{name: tc.dir + "/" + tc.name, data: []byte("selected")}
			license := archiveEntry{name: tc.dir + "/LICENSE", data: []byte("license")}
			entries := []archiveEntry{license, target}
			if tc.suffix == ".zip" {
				entries = append(entries, archiveEntry{name: tc.dir + "/frps.exe", data: []byte("other")})
			}
			var got bytes.Buffer
			data := testArchive(t, file, entries...)
			require.NoError(t, extractProgram(&got, data, file, tc.name))
			require.Equal(t, target.data, got.Bytes())
			require.Error(t, extractProgram(&got, data[:len(data)-4], file, tc.name))
			for name, invalid := range map[string][]archiveEntry{
				"missing":   {license},
				"empty":     {{name: target.name}},
				"duplicate": {target, target},
				"traversal": {target, {name: "../" + target.name, data: target.data}},
				"link":      {{name: target.name, link: true, data: target.data}},
			} {
				t.Run(name, func(t *testing.T) {
					require.Error(t, extractProgram(&got, testArchive(t, file, invalid...), file, tc.name))
				})
			}
		})
	}
}

func TestRejectOversizedProgram(t *testing.T) {
	// Only write the declared sizes, not the actual oversized contents.
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	_, err := z.CreateRaw(&zip.FileHeader{Name: "release/frpc.exe", UncompressedSize64: maxExecutableSize + 1})
	require.NoError(t, err)
	require.NoError(t, z.Close())
	var dst bytes.Buffer
	require.ErrorIs(t, extractProgram(&dst, buf.Bytes(), "release.zip", "frpc.exe"), ErrInvalid)
	buf.Reset()
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "release/frpc", Size: maxExecutableSize + 1}))
	require.NoError(t, gz.Close())
	require.ErrorIs(t, extractProgram(&dst, buf.Bytes(), "release.tar.gz", "frpc"), ErrInvalid)
	require.Zero(t, dst.Len())
}

// Build a minimal command for local preflight checks, without any networking.
func buildTestProgram(t *testing.T, product string) []byte {
	t.Helper()
	dir := t.TempDir()
	mod := "module " + commandPath + product + "\n\ngo 1.26.0\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o600))
	const main = `package main
import ("fmt"; "os"; "strings")
func main() {
	switch strings.Join(os.Args[1:], " ") {
	case "--version": fmt.Println("0.73.0-ui.10")
	case "verify -c valid.toml":
	default: os.Exit(1)
	}
}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte(main), 0o600))
	cmd := exec.CommandContext(t.Context(), "go", "build", "-buildvcs=false", "-ldflags=-s -w", "-o", "fixture", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)
	data, err := os.ReadFile(filepath.Join(dir, "fixture"))
	require.NoError(t, err)
	return data
}

func testExecutable(t *testing.T, name string, data []byte) executable {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, data, 0o700))
	e := snapshot(path)
	require.True(t, e.unchanged())
	return e
}

func TestInstallProgram(t *testing.T) {
	if runtime.GOARCH != "amd64" || (runtime.GOOS != "windows" && runtime.GOOS != "linux") {
		t.Skip("unsupported update platform")
	}
	const product = "frps"
	name := product
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	format, err := archiveFormat(product, runtime.GOOS, runtime.GOARCH)
	require.NoError(t, err)
	r := Release{Version: "0.73.0-ui.10"}
	r.File = fmt.Sprintf(format, r.Version)
	dir := strings.TrimSuffix(strings.TrimSuffix(r.File, ".zip"), ".tar.gz")
	program := buildTestProgram(t, product)
	require.Error(t, checkProgram(bytes.NewReader(program), "frpc"))
	archive := testArchive(t, r.File, archiveEntry{name: dir + "/" + name, data: program})
	r.Size, r.SHA256 = int64(len(archive)), fmt.Sprintf("%x", sha256.Sum256(archive))
	other := testExecutable(t, name, []byte("not frps"))
	require.ErrorIs(t, other.install(product, r, archive), ErrUnsupported)
	require.True(t, other.unchanged())
	original := append(bytes.Clone(program), 0)
	e := testExecutable(t, name, original)
	backup := e.path + "." + version.Full() + ".bak"

	bad := r
	bad.File = "../" + bad.File
	require.ErrorIs(t, e.install(product, bad, archive), ErrInvalid)
	require.ErrorIs(t, e.install(product, r, archive[1:]), ErrChecksum)
	bad = r
	bad.SHA256 = strings.Repeat("0", 64)
	require.ErrorIs(t, e.install(product, bad, archive), ErrChecksum)
	invalid := testArchive(t, r.File, archiveEntry{name: dir + "/" + name, data: []byte("not a program")})
	bad.Size, bad.SHA256 = int64(len(invalid)), fmt.Sprintf("%x", sha256.Sum256(invalid))
	require.ErrorIs(t, e.install(product, bad, invalid), ErrInvalid)
	require.True(t, e.unchanged())
	require.NoFileExists(t, backup)

	precheck := func(want, config string) error {
		return e.installChecked(product, r, archive, func(staged executable) error {
			return preflight(t.Context(), staged, want, []string{"-c", config})
		})
	}
	require.ErrorIs(t, precheck("0.73.0-ui.11", "valid.toml"), ErrInvalid)
	require.ErrorIs(t, precheck(r.Version, "invalid.toml"), ErrConfig)
	require.True(t, e.unchanged())
	require.NoFileExists(t, backup)
	require.NoError(t, precheck(r.Version, "valid.toml"))
	installed, err := os.ReadFile(e.path)
	require.NoError(t, err)
	require.Equal(t, program, installed)
	info, err := os.Stat(e.path)
	require.NoError(t, err)
	require.Equal(t, e.info.Mode(), info.Mode())
	old, err := os.ReadFile(backup)
	require.NoError(t, err)
	require.Equal(t, original, old)
	require.Error(t, e.install(product, r, archive))
	files, err := os.ReadDir(filepath.Dir(e.path))
	require.NoError(t, err)
	require.Len(t, files, 2)
}

func TestReplaceProgramFailure(t *testing.T) {
	e := testExecutable(t, "frpc", []byte("original"))
	backup := e.path + "." + version.Full() + ".bak"
	staged := e.path + ".new"
	// A missing staged file forces the second rename to fail on Windows.
	require.Error(t, e.replace(staged))
	require.True(t, e.unchanged())
	require.NoFileExists(t, backup)
	require.NoError(t, os.WriteFile(backup, []byte("keep"), 0o600))
	require.NoError(t, os.WriteFile(staged, []byte("new"), 0o600))
	require.Error(t, e.replace(staged))
	require.True(t, e.unchanged())
	data, err := os.ReadFile(backup)
	require.NoError(t, err)
	require.Equal(t, "keep", string(data))
}

func TestRejectChangedExecutable(t *testing.T) {
	e := testExecutable(t, "frpc", []byte("original"))
	other := e.path + ".other"
	require.NoError(t, os.WriteFile(other, []byte("external"), 0o700))
	require.NoError(t, os.Chtimes(other, e.info.ModTime(), e.info.ModTime()))
	require.NoError(t, os.Rename(other, e.path))
	require.False(t, e.unchanged())
	e.removeIfUnchanged()
	data, err := os.ReadFile(e.path)
	require.NoError(t, err)
	require.Equal(t, "external", string(data))
}
