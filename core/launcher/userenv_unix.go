//go:build !windows

package launcher

import (
	"os"
	"strings"
)

// UserEnv on Unix falls back to the daemon's env minus agent-session leakage.
// (Windows is the only supported target for now.)
func UserEnv() Env {
	e := NewEnv(os.Environ())
	for _, kv := range os.Environ() {
		k := kv[:max(0, strings.IndexByte(kv, '='))]
		if strings.HasPrefix(k, "CLAUDE") {
			e.Delete(k)
		}
	}
	return e
}
