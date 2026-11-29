package main

import (
	"os/exec"
	"regexp"
	"strings"
)

var (
	windowsAbs = regexp.MustCompile(`^[A-Za-z]:[\/]`)
	driveMount = regexp.MustCompile(`^/[A-Za-z]/`)
)

// undoMSYSPath gives back a path of the dev server that Git Bash turned
// into a Windows path before moa saw it: claude's Bash tool on Windows runs
// in Git Bash (MSYS), which rewrites a "/settings" argument to
// "C:/Program Files/Git/settings" (seen end to end). cygpath maps it back;
// a real Windows path (cygpath gives "/c/…") is left as it was.
func undoMSYSPath(arg string, getenv func(string) string, toUnix func(string) (string, error)) string {
	if getenv("MSYSTEM") == "" || !windowsAbs.MatchString(arg) {
		return arg
	}
	u, err := toUnix(arg)
	u = strings.TrimSpace(u)
	if err != nil || !strings.HasPrefix(u, "/") || driveMount.MatchString(u) {
		return arg
	}
	return u
}

func cygpathToUnix(p string) (string, error) {
	out, err := exec.Command("cygpath", "-u", p).Output()
	return string(out), err
}
