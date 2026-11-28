package daemon

import (
	"encoding/json"
	"os"
	"path/filepath"

	"moa/proto"
)

// writeDiscovery publishes how to reach this daemon. Written atomically so a
// reader never sees half a file.
func writeDiscovery(path string, info proto.DaemonInfo) error {
	b, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// removeDiscovery deletes daemon.json only if it still describes us (a newer
// daemon may have replaced it).
func removeDiscovery(path string, pid int) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var info proto.DaemonInfo
	if json.Unmarshal(b, &info) == nil && info.PID == pid {
		_ = os.Remove(path)
	}
}
