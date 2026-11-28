//go:build windows

package app

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// startDetached starts the daemon so it outlives this window: no console,
// own process group, and out of our job object when allowed (some launchers
// put apps in a kill-on-close job, which would take the daemon down with the
// window).
func startDetached(cmd *exec.Cmd) error {
	base := uint32(windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: base | windows.CREATE_BREAKAWAY_FROM_JOB}
	if err := cmd.Start(); err == nil {
		return nil
	}
	retry := exec.Command(cmd.Path, cmd.Args[1:]...)
	retry.Env = cmd.Env
	retry.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: base}
	if err := retry.Start(); err != nil {
		return err
	}
	*cmd = *retry
	return nil
}
