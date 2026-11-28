//go:build windows

package daemon

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// JoinKillOnCloseJob puts the daemon in a job that kills every descendant
// when the daemon exits for any reason (crash included), so agents never
// outlive it as orphans. The handle is intentionally never closed.
func JoinKillOnCloseJob() {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		return
	}
	_ = windows.AssignProcessToJobObject(job, windows.CurrentProcess())
}
