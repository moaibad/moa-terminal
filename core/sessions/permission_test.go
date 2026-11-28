package sessions

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moa/core/config"
	"moa/proto"
)

// Create refuses a permission mode the provider doesn't offer, and one that
// skips asking on a profile without skipPermissions, before anything starts.
func TestCreateValidatesPermission(t *testing.T) {
	m, _ := testManager(t)
	paths := m.cfg.Paths()
	if err := os.MkdirAll(filepath.Join(paths.Root, "scratch"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := `{"profiles":[{"id":"safe","provider":"claude","skipPermissions":false},{"id":"skip","provider":"claude","skipPermissions":true}]}`
	if err := os.WriteFile(paths.ConfigFile(), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := []struct{ profile, perm, why string }{
		{"safe", "bypassPermissions", "doesn't allow"},
		{"safe", "auto", "doesn't allow"},
		{"skip", "accept-edits", "unknown permission mode"},
		{"skip", "--dangerously-skip-permissions", "unknown permission mode"},
	}
	for _, b := range bad {
		_, err := m.Create(context.Background(), proto.SessionCreate{ProjectID: config.ScratchID, ProfileID: b.profile, Mode: proto.ModeNew, Permission: b.perm})
		if err == nil || !strings.Contains(err.Error(), b.why) {
			t.Errorf("%s/%s: %v", b.profile, b.perm, err)
		}
	}
	if len(m.List()) != 0 {
		t.Fatal("a session started")
	}
}
