// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

//go:build !windows

package update

import (
	"os"
	"runtime"
	"syscall"
)

// WaitForParent is a no-op on platforms that do not start a second process.
func WaitForParent() error { return nil }

func startSelf(path string) error {
	if runtime.GOOS != "linux" {
		return ErrUnsupported
	}
	// Keep the PID (including systemd's MainPID), working directory, arguments
	// and environment. Go's close-on-exec sockets release the listening ports.
	return syscall.Exec(path, os.Args, os.Environ())
}
