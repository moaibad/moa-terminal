//go:build !windows

package shell

import (
	"os"
	"path/filepath"
)

// candidates are tried in order, the user's own login shell first ($SHELL,
// what macOS Terminal and every Linux desktop start). By name, not by the
// absolute path in $SHELL, so a device.json binary override still applies
// and a newer shell on PATH wins over /bin.
//
// No arguments: a shell attached to a PTY is interactive already, and the
// session's environment is the one a login shell builds (launcher.UserEnv),
// so there is nothing left for -l to add.
func candidates() []shellCandidate {
	var out []shellCandidate
	if n := filepath.Base(os.Getenv("SHELL")); isShellName(n) {
		out = append(out, shellCandidate{n, nil})
	}
	for _, n := range []string{"zsh", "bash", "sh"} {
		if len(out) == 0 || out[0].name != n {
			out = append(out, shellCandidate{n, nil})
		}
	}
	return out
}

// isShellName rejects what filepath.Base returns for an unset or odd $SHELL
// (".", "/", ""), which would otherwise be looked up as a program.
func isShellName(n string) bool {
	switch n {
	case "", ".", "..", string(filepath.Separator):
		return false
	}
	return !filepath.IsAbs(n) && n == filepath.Base(n)
}
