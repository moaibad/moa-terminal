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

// pids: there is no job here; the process group would miss children a
// shell moved to their own group, so callers walk parent PIDs instead.
func (t *processTree) pids() ([]int, bool) { return nil, false }
