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

// pids asks the job for its members. The list is sized from the job's own
// count and retried once more processes appear between the two calls.
func (t *processTree) pids() ([]int, bool) {
	if t.job == 0 {
		return nil, false
	}
	// JOBOBJECT_BASIC_PROCESS_ID_LIST: two DWORD counts, then ULONG_PTR ids.
	const ptr = unsafe.Sizeof(uintptr(0))
	header := int(8 / ptr)
	n := 64
	for range 4 {
		buf := make([]uintptr, header+n)
		err := windows.QueryInformationJobObject(t.job, windows.JobObjectBasicProcessIdList,
			uintptr(unsafe.Pointer(&buf[0])), uint32(uintptr(len(buf))*ptr), nil)
		counts := (*[2]uint32)(unsafe.Pointer(&buf[0]))
		if err == windows.ERROR_MORE_DATA {
			n = int(counts[0]) + 16
			continue
		}
		if err != nil {
			return nil, false
		}
		inList := min(int(counts[1]), n)
		out := make([]int, 0, inList)
		for _, id := range buf[header : header+inList] {
			out = append(out, int(id))
		}
		return out, true
	}
	return nil, false
}
