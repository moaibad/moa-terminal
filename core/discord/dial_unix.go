//go:build !windows

package discord

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// socketPaths lists where the Discord app may listen, in the order to try:
// its runtime folder, then the temp folders (macOS puts it in $TMPDIR), each
// also inside the Flatpak and Snap sandboxes it runs in on Linux. Discord,
// PTB and Canary each take the first free discord-ipc-N.
func socketPaths(getenv func(string) string) []string {
	var dirs []string
	seen := map[string]bool{}
	for _, d := range []string{getenv("XDG_RUNTIME_DIR"), getenv("TMPDIR"), getenv("TMP"), getenv("TEMP"), "/tmp"} {
		if d == "" || seen[d] {
			continue
		}
		seen[d] = true
		dirs = append(dirs, d, filepath.Join(d, "app", "com.discordapp.Discord"), filepath.Join(d, "snap.discord"))
	}
	var out []string
	for _, d := range dirs {
		for i := range 10 {
			out = append(out, filepath.Join(d, "discord-ipc-"+strconv.Itoa(i)))
		}
	}
	return out
}

func dial() (io.ReadWriteCloser, error) {
	var last error = errNotRunning
	for _, p := range socketPaths(os.Getenv) {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		c, err := net.DialTimeout("unix", p, time.Second)
		if err == nil {
			return c, nil
		}
		last = err
	}
	return nil, last
}
