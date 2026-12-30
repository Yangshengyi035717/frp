// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package update

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"

	"golang.org/x/sys/windows"
)

const parentHandleEnv = "FRP_UPDATE_PARENT_HANDLE"

func startSelf(path string) error {
	// Inherit a wait-only handle, not a PID which the OS could recycle. Do not
	// give the child any other process handles or open a separate console.
	self := windows.CurrentProcess()
	var parent windows.Handle
	if err := windows.DuplicateHandle(self, self, self, &parent, windows.SYNCHRONIZE, true, 0); err != nil {
		return err
	}
	defer windows.CloseHandle(parent)
	cmd := exec.Command(path, os.Args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), parentHandleEnv+"="+strconv.FormatUint(uint64(parent), 10))
	cmd.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: []syscall.Handle{syscall.Handle(parent)}}
	if err := cmd.Start(); err != nil {
		return err
	}
	os.Exit(0)
	return nil
}

// WaitForParent runs before either command binds ports or opens its log file.
func WaitForParent() error {
	raw, ok := os.LookupEnv(parentHandleEnv)
	if !ok {
		return nil
	}
	if err := os.Unsetenv(parentHandleEnv); err != nil {
		return err
	}
	value, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil || value == 0 {
		return ErrRestart
	}
	parent := windows.Handle(value)
	defer windows.CloseHandle(parent)
	if result, err := windows.WaitForSingleObject(parent, 15000); err != nil || result != windows.WAIT_OBJECT_0 {
		return ErrRestart
	}
	return nil
}
