//go:build !windows

package pty

import "syscall"

type processTree struct{ pid int }

func newProcessTree(pid int) (processTree, error) { return processTree{pid: pid}, nil }

func (t *processTree) kill() {
	if t.pid > 0 {
		_ = syscall.Kill(-t.pid, syscall.SIGKILL)
	}
}

func (t *processTree) close() { t.pid = 0 }
