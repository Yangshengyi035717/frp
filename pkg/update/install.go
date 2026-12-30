// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"debug/buildinfo"
	"debug/elf"
	"debug/pe"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"syscall"

	"github.com/fatedier/frp/pkg/util/version"
)

const (
	commandPath       = "github.com/fatedier/frp/cmd/"
	maxExecutableSize = 64 << 20
)

type executable struct {
	path string
	info os.FileInfo
}

// Capture the file ID at startup, not at update time. On Windows os.Stat can
// defer the ID lookup until os.SameFile, so stat an open handle instead.
var running = startupExecutable()

func startupExecutable() executable {
	path, err := os.Executable()
	if err != nil {
		return executable{}
	}
	if runtime.GOOS == "linux" {
		info, _ := os.Stat("/proc/self/exe")
		return executable{path, info}
	}
	return snapshot(path)
}

func snapshot(path string) executable {
	f, err := os.Open(path)
	if err != nil {
		return executable{}
	}
	defer f.Close()
	info, _ := f.Stat()
	return executable{path, info}
}

func (e executable) unchanged() bool {
	info, err := os.Lstat(e.path)
	return err == nil && e.info != nil && info.Mode().IsRegular() && os.SameFile(info, e.info) &&
		info.Mode() == e.info.Mode() && info.Size() == e.info.Size() && info.ModTime().Equal(e.info.ModTime())
}

func (e executable) removeIfUnchanged() {
	if e.unchanged() {
		_ = os.Remove(e.path)
	}
}

// Install replaces only the running frpc or frps binary. The caller must have
// confirmed the release with the user. The new binary takes effect on restart.
func Install(product string, release Release, archive []byte) error {
	if !runningProduct(product) {
		return ErrUnsupported
	}
	return running.install(product, release, archive)
}

func (e executable) install(product string, release Release, archive []byte) error {
	return e.installChecked(product, release, archive, nil)
}

func (e executable) installChecked(product string, release Release, archive []byte, preflight func(executable) error) error {
	if err := release.validate(product, runtime.GOOS, runtime.GOARCH); err != nil {
		return err
	}
	if err := release.verify(archive); err != nil {
		return err
	}
	name := product
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if filepath.Base(e.path) != name || !e.unchanged() {
		return errors.New("running executable is missing, renamed or changed")
	}
	current, err := buildinfo.ReadFile(e.path)
	if err != nil || current.Path != commandPath+product {
		return ErrUnsupported
	}
	if _, err := versionParts(version.Full()); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(e.path), "."+name+".update-*"+filepath.Ext(name))
	if err != nil {
		return err
	}
	if err = extractProgram(f, archive, release.File, name); err == nil {
		err = checkProgram(f, product)
	}
	if err == nil {
		err = f.Chmod(e.info.Mode().Perm())
	}
	if err == nil {
		err = f.Sync()
	}
	info, statErr := f.Stat()
	staged := executable{f.Name(), info}
	defer staged.removeIfUnchanged()
	if err := errors.Join(err, statErr, f.Close()); err != nil {
		return err
	}
	if !staged.unchanged() {
		return errors.New("staged executable changed during update")
	}
	if preflight != nil {
		if err := preflight(staged); err != nil {
			return err
		}
		if !staged.unchanged() {
			return errors.New("staged executable changed during preflight")
		}
	}
	return e.replace(staged.path)
}

// Archive names are compared verbatim, never joined to a filesystem path.
func extractProgram(dst io.Writer, archive []byte, file, name string) error {
	src := bytes.NewReader(archive)
	if dir, ok := strings.CutSuffix(file, ".zip"); ok {
		return extractZIP(dst, src, dir, name)
	}
	dir, ok := strings.CutSuffix(file, ".tar.gz")
	if !ok {
		return ErrInvalid
	}
	return extractTarGZ(dst, src, dir, name)
}

func extractZIP(dst io.Writer, src *bytes.Reader, dir, name string) error {
	z, err := zip.NewReader(src, src.Size())
	if err != nil {
		return err
	}
	allowed := map[string]bool{dir + "/frpc.exe": true, dir + "/frps.exe": true, dir + "/LICENSE": true}
	var program *zip.File
	for _, entry := range z.File {
		if !allowed[entry.Name] || !entry.Mode().IsRegular() || entry.UncompressedSize64 > maxExecutableSize {
			return ErrInvalid
		}
		delete(allowed, entry.Name)
		if entry.Name == dir+"/"+name {
			program = entry
		}
	}
	if program == nil || program.UncompressedSize64 == 0 {
		return ErrInvalid
	}
	r, err := program.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	n, err := io.Copy(dst, io.LimitReader(r, maxExecutableSize+1))
	if err == nil && uint64(n) != program.UncompressedSize64 {
		return ErrInvalid
	}
	return err
}

func extractTarGZ(dst io.Writer, src *bytes.Reader, dir, name string) error {
	gz, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	defer gz.Close()
	gz.Multistream(false)
	// Bound the whole stream, including skipped members and tar metadata.
	limited := &io.LimitedReader{R: gz, N: maxExecutableSize + (1 << 20)}
	tr := tar.NewReader(limited)
	target := dir + "/" + name
	allowed := map[string]bool{target: true, dir + "/LICENSE": true}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if !allowed[h.Name] || h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > maxExecutableSize {
			return ErrInvalid
		}
		delete(allowed, h.Name)
		if h.Name == target {
			if _, err := io.Copy(dst, tr); err != nil {
				return err
			}
		}
	}
	// Read through the gzip checksum even if tar ended at a padding block.
	if _, err := io.Copy(io.Discard, limited); err != nil {
		return err
	}
	if limited.N == 0 || src.Len() != 0 || allowed[target] {
		return ErrInvalid
	}
	return nil
}

func checkProgram(src io.ReaderAt, product string) error {
	if runtime.GOOS == "windows" {
		p, err := pe.NewFile(src)
		if err != nil || p.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || p.Characteristics&pe.IMAGE_FILE_EXECUTABLE_IMAGE == 0 ||
			p.Characteristics&pe.IMAGE_FILE_DLL != 0 {
			return ErrInvalid
		}
		if _, ok := p.OptionalHeader.(*pe.OptionalHeader64); !ok {
			return ErrInvalid
		}
	} else {
		f, err := elf.NewFile(src)
		if err != nil || f.Machine != elf.EM_X86_64 || f.Class != elf.ELFCLASS64 || (f.Type != elf.ET_EXEC && f.Type != elf.ET_DYN) {
			return ErrInvalid
		}
	}
	info, err := buildinfo.Read(src)
	if err != nil || info.Path != commandPath+product ||
		!slices.Contains(info.Settings, debug.BuildSetting{Key: "GOOS", Value: runtime.GOOS}) ||
		!slices.Contains(info.Settings, debug.BuildSetting{Key: "GOARCH", Value: runtime.GOARCH}) {
		return ErrInvalid
	}
	return nil
}

func (e executable) backup() executable {
	return executable{e.path + "." + version.Full() + ".bak", e.info}
}

func (e executable) replace(staged string) error {
	changed := errors.New("executable changed during update")
	if !e.unchanged() {
		return changed
	}
	backup := e.backup()
	if runtime.GOOS == "windows" {
		// Windows won't overwrite a running image. syscall.Rename uses MoveFile
		// without REPLACE_EXISTING, preserving any existing backup or new file.
		if err := syscall.Rename(e.path, backup.path); err != nil {
			return fmt.Errorf("back up executable: %w", err)
		}
		err := changed
		if backup.unchanged() {
			err = syscall.Rename(staged, e.path)
		}
		if err != nil {
			if rollback := syscall.Rename(backup.path, e.path); rollback != nil {
				return fmt.Errorf("%w: replace executable: %w; restore backup: %w", ErrRollback, err, rollback)
			}
			return err
		}
		return nil
	}
	// A hard link preserves the old inode without a gap in the live path.
	if err := os.Link(e.path, backup.path); err != nil {
		return err
	}
	err := changed
	if backup.unchanged() && e.unchanged() {
		err = os.Rename(staged, e.path)
	}
	if err != nil {
		backup.removeIfUnchanged()
	}
	return err
}
