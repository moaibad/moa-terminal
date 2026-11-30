//go:build !windows

package discord

import (
	"path/filepath"
	"testing"
)

func TestSocketPathsOrder(t *testing.T) {
	env := map[string]string{"XDG_RUNTIME_DIR": "/run/user/1000", "TMPDIR": "/var/folders/x/T", "TMP": "/var/folders/x/T"}
	got := socketPaths(func(k string) string { return env[k] })
	if got[0] != "/run/user/1000/discord-ipc-0" || got[9] != "/run/user/1000/discord-ipc-9" {
		t.Fatalf("first = %v", got[:10])
	}
	want := filepath.Join("/var/folders/x/T", "discord-ipc-0")
	n := 0
	for _, p := range got {
		if p == want {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%s listed %d times", want, n)
	}
	if got[len(got)-1] != "/tmp/snap.discord/discord-ipc-9" {
		t.Fatalf("last = %s", got[len(got)-1])
	}
}
