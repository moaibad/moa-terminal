package providers

import (
	"testing"

	"moa/proto"
)

func TestPermissionFor(t *testing.T) {
	opts := []proto.PermissionOption{{ID: "ask"}, {ID: "edits"}, {ID: "auto", Bypass: true}, {ID: "skip", Bypass: true}}
	cases := []struct {
		id   string
		skip bool
		want string
		err  bool
	}{
		{"", false, "ask", false},
		{"", true, "skip", false}, // skipPermissions keeps its old meaning
		{"edits", false, "edits", false},
		{"edits", true, "edits", false}, // a non-bypass pick drops the bypass
		{"skip", true, "skip", false},
		{"auto", true, "auto", false},
		{"skip", false, "", true},
		{"auto", false, "", true},
		{"nope", true, "", true},
		{"--dangerously-skip-permissions", true, "", true},
	}
	for _, c := range cases {
		got, err := PermissionFor(opts, c.id, c.skip)
		if (err != nil) != c.err || got.ID != c.want {
			t.Errorf("%q skip=%v: got %q, %v", c.id, c.skip, got.ID, err)
		}
	}
	if _, err := PermissionFor(nil, "", true); err != nil {
		t.Fatal(err)
	}
	if _, err := PermissionFor(nil, "plan", true); err == nil {
		t.Fatal("a mode accepted for an agent without modes")
	}
}
