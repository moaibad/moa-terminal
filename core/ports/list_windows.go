package ports

import (
	"context"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"

	"moa/proto"
)

// processTable is the fallback when the session has no job: a toolhelp
// snapshot gives every process's parent, so the tree can be walked.
func processTable(context.Context) ([]proc, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snap)
	var procs []proc
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		procs = append(procs, proc{pid: int(e.ProcessID), ppid: int(e.ParentProcessID)})
	}
	return procs, nil
}

// listening reads both TCP tables (cheap: no process is spawned) and names
// only the few processes that own a listener in pids.
func listening(_ context.Context, pids map[int]bool) ([]proto.ListeningPort, error) {
	v4, err := tcpListeners(windows.AF_INET)
	if err != nil {
		return nil, err
	}
	// IPv6 may be disabled on the machine; the IPv4 listeners still count.
	v6, _ := tcpListeners(windows.AF_INET6)
	names := map[int]string{}
	var out []proto.ListeningPort
	for _, l := range append(v4, v6...) {
		if !pids[l.PID] {
			continue
		}
		name, ok := names[l.PID]
		if !ok {
			name = imageName(l.PID)
			names[l.PID] = name
		}
		l.Process = name
		out = append(out, l)
	}
	return out, nil
}

// imageName is the executable's file name ("node.exe"), or "" when the
// process is gone or not ours to query.
func imageName(pid int) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return ""
	}
	return filepath.Base(windows.UTF16ToString(buf[:n]))
}
