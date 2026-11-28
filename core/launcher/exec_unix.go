//go:build !windows

package launcher

import (
	"os/exec"
	"syscall"
)

// hideWindow gives the helper its own process group so killTree can end its
// children too.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func contain(cmd *exec.Cmd) {}

func killTree(cmd *exec.Cmd) {
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
