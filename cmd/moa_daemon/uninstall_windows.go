package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// installedItems is what scripts/install.ps1 adds besides ~/.moa/bin.
func installedItems() []installedThing {
	return []installedThing{
		{what: "Start Menu shortcut", path: filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\moa.lnk`)},
	}
}

// stopMoaProcesses ends moa's programs that run from binDir (the window,
// a daemon that didn't stop), but not this one: their files can't be
// removed while they run.
func stopMoaProcesses(binDir string) int {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(snap)
	self := uint32(os.Getpid())
	prefix := strings.ToLower(filepath.Clean(binDir)) + `\`
	n := 0
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if e.ProcessID == self {
			continue
		}
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, e.ProcessID)
		if err != nil {
			continue
		}
		buf := make([]uint16, 1024)
		size := uint32(len(buf))
		if windows.QueryFullProcessImageName(h, 0, &buf[0], &size) == nil &&
			strings.HasPrefix(strings.ToLower(windows.UTF16ToString(buf[:size])), prefix) &&
			windows.TerminateProcess(h, 1) == nil {
			_, _ = windows.WaitForSingleObject(h, 5000)
			n++
		}
		windows.CloseHandle(h)
	}
	return n
}

// removeRoot removes moa's folder. This program runs from inside it, and
// Windows won't delete a running program's file: everything else goes now,
// and a hidden cmd removes the rest a moment after this process exits.
func removeRoot(root string) error {
	self, _ := os.Executable()
	inside := self != "" && strings.HasPrefix(strings.ToLower(filepath.Clean(self)), strings.ToLower(filepath.Clean(root))+`\`)
	if !inside {
		return os.RemoveAll(root)
	}
	var first error
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || p == root || d.IsDir() || strings.EqualFold(p, self) {
			return nil
		}
		if err := os.Remove(p); err != nil && first == nil {
			first = err
		}
		return nil
	})
	// The command line is given whole: Go would escape the quotes around
	// the folder as \" for its argv, which cmd doesn't read.
	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine:       `cmd.exe /c ping -n 3 127.0.0.1 >nul & rmdir /s /q "` + root + `"`,
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW | windows.DETACHED_PROCESS,
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return first
}
