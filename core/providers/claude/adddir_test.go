package claude

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"moa/core/home"
	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

// Attachments are readable through a Read rule, never --add-dir (which makes
// claude ask to trust the folder in every session).
func TestLaunchAllowsReadingAttachments(t *testing.T) {
	root := t.TempDir()
	p := New(providers.Deps{
		Paths:   home.Paths{Root: root},
		Resolve: func(string) (launcher.Command, error) { return launcher.Command{Path: "claude"}, nil },
	})
	state := t.TempDir()
	req := providers.LaunchRequest{Mode: proto.ModeNew, StateDir: state, Env: launcher.NewEnv(nil),
		AddDirs: []string{filepath.Join(root, "missing"), root}}
	spec, err := p.Launch(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(spec.Args, "--add-dir") {
		t.Fatalf("--add-dir passed: %q", spec.Args)
	}
	b, err := os.ReadFile(filepath.Join(state, "claude-settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Permissions struct {
			Allow []string `json:"allow"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	want := "Read(" + posixRulePath(root) + "/**)"
	if !slices.Contains(s.Permissions.Allow, want) || len(s.Permissions.Allow) != 1 {
		t.Fatalf("allow %q, want only %q", s.Permissions.Allow, want)
	}
}

func TestPosixRulePath(t *testing.T) {
	if got := posixRulePath(`C:\Users\a b\.moa\state\attachments`); got != "//c/Users/a b/.moa/state/attachments" {
		t.Fatalf("%q", got)
	}
}
