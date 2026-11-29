//go:build windows

package app

import "os/exec"

// exeExt is what an executable is called on this platform.
const exeExt = ".exe"

// revealFolder shows a folder in the file manager. Start, not Run:
// explorer.exe exits 1 even when it opened the folder.
func revealFolder(dir string) error {
	return exec.Command("explorer.exe", dir).Start()
}
