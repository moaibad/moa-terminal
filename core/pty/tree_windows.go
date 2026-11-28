//go:build windows

package pty

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// processTree is a Windows Job Object holding the session's processes. Its
// methods are only called under Process.mu, and close zeroes the handle, so
// a freed (possibly reused) handle is never terminated.
type processTree struct {
	job windows.Handle
}

func newProcessTree(pid int) (processTree, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return processTree{}, fmt.Errorf("create job: %w", err)
	}
	t := processTree{job: job}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		return t, fmt.Errorf("set kill-on-close: %w", err)
	}
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return t, fmt.Errorf("open process %d: %w", pid, err)
	}
	defer windows.CloseHandle(h)
	if err := windows.AssignProcessToJobObject(job, h); err != nil {
		return t, fmt.Errorf("assign process %d to job: %w", pid, err)
	}
	return t, nil
}

func (t *processTree) kill() {
	if t.job != 0 {
		_ = windows.TerminateJobObject(t.job, 1)
	}
}

func (t *processTree) close() {
	if t.job != 0 {
		_ = windows.CloseHandle(t.job) // KILL_ON_JOB_CLOSE ends anything left
		t.job = 0
	}
}
