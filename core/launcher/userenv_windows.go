//go:build windows

package launcher

import (
	"os"

	"golang.org/x/sys/windows"
)

// UserEnv builds the environment Windows would give a freshly started program
// for this user (CreateEnvironmentBlock without inheriting our own env), so
// variables set after moa started (PATH, API keys) are picked up and nothing
// leaks from the daemon's parent process.
func UserEnv() Env {
	tok := windows.GetCurrentProcessToken()
	list, err := tok.Environ(false)
	if err != nil || len(list) == 0 {
		return NewEnv(os.Environ())
	}
	return NewEnv(list)
}
