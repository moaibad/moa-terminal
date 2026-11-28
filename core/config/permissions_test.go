package config

import (
	"os"
	"testing"

	"moa/core/home"
	"moa/proto"
)

func TestSnapshotCarriesPermissions(t *testing.T) {
	p := home.Paths{Root: t.TempDir()}
	_ = os.MkdirAll(p.Config(), 0o755)
	_ = os.WriteFile(p.ConfigFile(), []byte(`{"profiles":[{"id":"c","provider":"claude"}]}`), 0o644)
	caps := func(string) (proto.ProfileCapabilities, bool) {
		return proto.ProfileCapabilities{Permissions: true}, true
	}
	perms := func(provider string) []proto.PermissionOption {
		return []proto.PermissionOption{{ID: provider + "-ask"}}
	}
	snap := NewService(p, nil, caps).WithPermissions(perms).Snapshot()
	if len(snap.Profiles) != 1 || len(snap.Profiles[0].Permissions) != 1 || snap.Profiles[0].Permissions[0].ID != "claude-ask" {
		t.Fatalf("%+v", snap.Profiles)
	}
}
