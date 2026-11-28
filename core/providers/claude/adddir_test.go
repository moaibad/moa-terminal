package claude

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"moa/core/home"
	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

func TestLaunchAddDirOnlyWhenPresent(t *testing.T) {
	root := t.TempDir()
	p := New(providers.Deps{
		Paths:   home.Paths{Root: root},
		Resolve: func(string) (launcher.Command, error) { return launcher.Command{Path: "claude"}, nil },
	})
	req := providers.LaunchRequest{Mode: proto.ModeNew, StateDir: t.TempDir(), Env: launcher.NewEnv(nil),
		AddDirs: []string{filepath.Join(root, "missing"), root}}
	spec, err := p.Launch(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.Index(spec.Args, "--add-dir")
	if i < 0 || spec.Args[i+1] != root || slices.Contains(spec.Args, filepath.Join(root, "missing")) {
		t.Fatalf("args %q", spec.Args)
	}
	// claude's --add-dir is variadic: a flag must follow it.
	if len(spec.Args) <= i+2 || spec.Args[i+2][0] != '-' {
		t.Fatalf("nothing ends the --add-dir list: %q", spec.Args)
	}
	req.AddDirs = nil
	if spec, _ := p.Launch(context.Background(), req); slices.Contains(spec.Args, "--add-dir") {
		t.Fatalf("add-dir without dirs: %q", spec.Args)
	}
}
