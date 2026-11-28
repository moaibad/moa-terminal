//go:build windows

package launcher

import (
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// hideWindow stops console children of the (windowless) daemon from popping
// up their own console windows.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}

// jobs holds the kill-on-close job of each helper started with Start. Both
// the exit watcher and KillTree take it out with LoadAndDelete, so exactly
// one of them closes the handle.
var jobs sync.Map // *exec.Cmd -> windows.Handle

// contain puts a just-started helper in its own job. Failing that is not
// fatal: the helper runs, and KillTree still finds its children by walking
// the process list.
func contain(cmd *exec.Cmd) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		_ = windows.CloseHandle(job)
		return
	}
	ph, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, uint32(cmd.Process.Pid))
	if err != nil {
		_ = windows.CloseHandle(job)
		return
	}
	if err := windows.AssignProcessToJobObject(job, ph); err != nil {
		_ = windows.CloseHandle(ph)
		_ = windows.CloseHandle(job)
		return
	}
	jobs.Store(cmd, job)
	go func() {
		_, _ = windows.WaitForSingleObject(ph, windows.INFINITE)
		_ = windows.CloseHandle(ph)
		if j, ok := jobs.LoadAndDelete(cmd); ok {
			_ = windows.CloseHandle(j.(windows.Handle)) // ends anything it left behind
		}
	}()
}

func killTree(cmd *exec.Cmd) {
	if j, ok := jobs.LoadAndDelete(cmd); ok {
		_ = windows.TerminateJobObject(j.(windows.Handle), 1)
		_ = windows.CloseHandle(j.(windows.Handle))
	}
	// Helpers started with plain cmd.Start/Run have no job, and children
	// spawned before contain() ran are not in it either.
	for _, pid := range descendants(uint32(cmd.Process.Pid)) {
		if h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid); err == nil {
			_ = windows.TerminateProcess(h, 1)
			_ = windows.CloseHandle(h)
		}
	}
}

// descendants lists every process below root. A child must have been
// created after its parent, so a recycled parent pid never pulls in
// unrelated processes.
func descendants(root uint32) []uint32 {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	children := map[uint32][]uint32{}
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if e.ProcessID != e.ParentProcessID {
			children[e.ParentProcessID] = append(children[e.ParentProcessID], e.ProcessID)
		}
	}
	var out []uint32
	seen := map[uint32]bool{root: true}
	queue := []uint32{root}
	for len(queue) > 0 {
		parent := queue[0]
		queue = queue[1:]
		born, ok := createdAt(parent)
		if !ok {
			continue
		}
		for _, c := range children[parent] {
			if seen[c] {
				continue
			}
			if cb, ok := createdAt(c); !ok || cb < born {
				continue
			}
			seen[c] = true
			out = append(out, c)
			queue = append(queue, c)
		}
	}
	return out
}

func createdAt(pid uint32) (int64, bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 0, false
	}
	defer windows.CloseHandle(h)
	var c, x, k, u windows.Filetime
	if windows.GetProcessTimes(h, &c, &x, &k, &u) != nil {
		return 0, false
	}
	return c.Nanoseconds(), true
}
