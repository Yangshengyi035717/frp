// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
)

// Stage saves a verified release alongside the running command without replacing
// it. The optional callback reports cumulative archive bytes, not installation.
func Stage(ctx context.Context, product string, r Release, progress func(int64)) (string, error) {
	if !runningProduct(product) {
		return "", ErrUnsupported
	}
	return githubClient{}.stage(ctx, running, product, r, progress)
}

// CachedArchive returns a path only for an intact package matching the latest
// release. A version check must never create files or fetch an asset.
func CachedArchive(product string, r Release) string {
	if !runningProduct(product) {
		return ""
	}
	return running.cachedArchive(product, r)
}

func (e executable) cachedArchive(product string, r Release) string {
	path, err := e.archivePath(product, r)
	if err != nil || r.copyStaged(path, io.Discard) != nil {
		return ""
	}
	return path
}

// ReadStaged derives the path again and verifies the exact bytes to install.
// Neither the archive path nor its name is accepted from the dashboard.
func ReadStaged(product string, r Release) ([]byte, error) {
	if !runningProduct(product) {
		return nil, ErrUnsupported
	}
	return running.readStaged(product, r)
}

func runningProduct(product string) bool {
	info, ok := debug.ReadBuildInfo()
	return ok && info.Path == commandPath+product
}

func (e executable) archivePath(product string, r Release) (string, error) {
	if err := r.validate(product, runtime.GOOS, runtime.GOARCH); err != nil {
		return "", err
	}
	if r.assetID <= 0 {
		return "", ErrInvalid
	}
	name := product
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if !filepath.IsAbs(e.path) || filepath.Base(e.path) != name || !e.unchanged() {
		return "", ErrUnsupported
	}
	return filepath.Join(filepath.Dir(e.path), r.File), nil
}

func (c githubClient) stage(ctx context.Context, e executable, product string, r Release, progress func(int64)) (string, error) {
	path, err := e.archivePath(product, r)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		if err != nil || r.copyStaged(path, io.Discard) != nil {
			return "", ErrSave
		}
		if progress != nil {
			progress(r.Size)
		}
		return path, nil
	}
	f, err := os.CreateTemp(filepath.Dir(path), "."+r.File+".part-*")
	if err != nil {
		return "", ErrSave
	}
	err = c.downloadTo(ctx, r, f, progress)
	if err == nil && f.Sync() != nil {
		err = ErrSave
	}
	info, statErr := f.Stat()
	tmp := executable{f.Name(), info}
	defer tmp.removeIfUnchanged()
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if statErr != nil || closeErr != nil || info.Size() != r.Size || !tmp.unchanged() || !e.unchanged() {
		return "", ErrSave
	}
	// Linking the complete file publishes it without a window where a competing
	// download, existing file, or symlink at the final name could be overwritten.
	saved := executable{path, info}
	if err := os.Link(tmp.path, path); err != nil {
		if !errors.Is(err, os.ErrExist) || r.copyStaged(path, io.Discard) != nil {
			return "", ErrSave
		}
	} else if !saved.unchanged() {
		return "", ErrSave
	}
	return path, nil
}

func (e executable) readStaged(product string, r Release) ([]byte, error) {
	path, err := e.archivePath(product, r)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.Grow(int(r.Size)) // Already bounded by Release.validate.
	if err := r.copyStaged(path, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (r Release) copyStaged(path string, dst io.Writer) error {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ErrSave
	}
	f, err := os.OpenInRoot(filepath.Dir(path), r.File)
	if err != nil {
		return ErrSave
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return ErrSave
	}
	if opened.Size() != r.Size {
		return ErrChecksum
	}
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, sum), io.LimitReader(f, r.Size+1))
	saved := executable{path, opened}
	if err != nil || !saved.unchanged() {
		return ErrSave
	}
	return r.verifyDigest(n, sum.Sum(nil))
}
