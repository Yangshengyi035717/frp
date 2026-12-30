// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package update

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/fatedier/frp/pkg/util/version"
)

var (
	ErrConfig   = errors.New("new executable could not verify the current configuration")
	ErrRestart  = errors.New("could not start the new executable")
	ErrRollback = errors.New("could not safely restore the previous executable")
)

// PrepareRestart reads only a previously verified local archive. The caller must
// reconfirm the release with GitHub and the administrator before invoking this.
// On success, flush the HTTP response and invoke the returned function once.
func PrepareRestart(ctx context.Context, product string, r Release) (func() error, error) {
	if order, err := Compare(r.Version, version.Full()); err != nil || order <= 0 {
		return nil, ErrInvalid
	}
	archive, err := ReadStaged(product, r)
	if err != nil {
		return nil, err
	}
	var installed executable
	err = running.installChecked(product, r, archive, func(staged executable) error {
		if err := preflight(ctx, staged, r.Version, os.Args[1:]); err != nil {
			return err
		}
		installed = executable{running.path, staged.info}
		return ctx.Err()
	})
	if err != nil {
		return nil, err
	}
	return func() error { return running.relaunch(installed, startSelf) }, nil
}

// Check the actual version and parse the on-disk configuration with the new
// program before touching the running image. Never expose command output: it
// can include sensitive configuration details. Arguments never come from HTTP.
func preflight(ctx context.Context, staged executable, want string, args []string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, staged.path, "--version").Output()
	if err != nil {
		return ErrRestart
	}
	if strings.TrimSpace(string(out)) != want || !staged.unchanged() {
		return ErrInvalid
	}
	if err := exec.CommandContext(ctx, staged.path, append([]string{"verify"}, args...)...).Run(); err != nil {
		return ErrConfig
	}
	return nil
}

// The old process is still serving until the OS accepts the handoff. On a
// launch failure restore the old name, but never overwrite a third-party change.
func (e executable) relaunch(installed executable, launch func(string) error) error {
	backup := e.backup()
	if installed.path != e.path || !installed.unchanged() || !backup.unchanged() {
		return ErrRollback
	}
	if err := launch(e.path); err != nil {
		if !installed.unchanged() || !backup.unchanged() || os.Rename(backup.path, e.path) != nil {
			return ErrRollback
		}
		return ErrRestart
	}
	return nil
}
