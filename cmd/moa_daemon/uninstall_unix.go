//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

// installedItems is what the installer adds besides ~/.moa/bin: the app on
// macOS.
func installedItems() []installedThing {
	if runtime.GOOS != "darwin" {
		return nil
	}
	h, _ := os.UserHomeDir()
	return []installedThing{{what: "moa.app", path: filepath.Join(h, "Applications", "moa.app")}}
}

// stopMoaProcesses ends moa's programs that run from binDir or the app,
// but not this one.
func stopMoaProcesses(binDir string) int {
	out, err := exec.Command("ps", "-axo", "pid=,command=").Output()
	if err != nil {
		return 0
	}
	prefixes := []string{filepath.Clean(binDir) + "/"}
	for _, it := range installedItems() {
		prefixes = append(prefixes, it.path+"/")
	}
	self := os.Getpid()
	n := 0
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		pid, err := strconv.Atoi(f[0])
		if err != nil || pid == self {
			continue
		}
		for _, p := range prefixes {
			if strings.HasPrefix(f[1], p) {
				if syscall.Kill(pid, syscall.SIGTERM) == nil {
					n++
				}
				break
			}
		}
	}
	return n
}

// removeRoot removes moa's folder; a running program's file can go on Unix.
func removeRoot(root string) error { return os.RemoveAll(root) }
