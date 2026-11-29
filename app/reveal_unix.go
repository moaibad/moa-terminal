//go:build !windows

package app

import (
	"os/exec"
	"runtime"
)

// exeExt is what an executable is called on this platform.
const exeExt = ""

// revealFolder shows a folder in the file manager: Finder on macOS, whatever
// the desktop registered elsewhere. Start, not Run, to match Windows and
// because `open` returning late tells us nothing useful.
func revealFolder(dir string) error {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	return exec.Command(opener, dir).Start()
}
