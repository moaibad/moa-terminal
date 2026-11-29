package agy

import (
	"context"
	"slices"
	"testing"

	"moa/core/home"
	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

// agy must not get --add-dir: it would record the added folder as the
// conversation's folder, hiding the conversation from its project.
func TestLaunchNeverAddsDirs(t *testing.T) {
	root := t.TempDir()
	p := New(providers.Deps{
		Paths:   home.Paths{Root: root},
		Resolve: func(string) (launcher.Command, error) { return launcher.Command{Path: "agy"}, nil },
	})
	req := providers.LaunchRequest{Mode: proto.ModeResume, ResumeID: "abc", Env: launcher.NewEnv(nil), AddDirs: []string{root}}
	spec, err := p.Launch(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(spec.Args, "--add-dir") {
		t.Fatalf("args %q", spec.Args)
	}
}

// agy's update check flashes a terminal window, so no agy moa starts runs
// it; a profile may still turn it back on.
func TestAgyNeverAutoUpdates(t *testing.T) {
	p := New(providers.Deps{
		Paths:   home.Paths{Root: t.TempDir()},
		Resolve: func(string) (launcher.Command, error) { return launcher.Command{Path: "agy"}, nil },
		Env:     func() launcher.Env { return launcher.NewEnv(nil) },
	})
	if got := p.env().Get(noAutoUpdate); got != "true" {
		t.Fatalf("helper env %s=%q", noAutoUpdate, got)
	}
	req := providers.LaunchRequest{Env: launcher.NewEnv(nil)}
	spec, err := p.Launch(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if got := spec.Env.Get(noAutoUpdate); got != "true" {
		t.Fatalf("tab env %s=%q", noAutoUpdate, got)
	}
	req.Profile.Env = map[string]string{noAutoUpdate: "false"}
	if spec, _ = p.Launch(context.Background(), req); spec.Env.Get(noAutoUpdate) != "false" {
		t.Fatalf("profile override lost: %q", spec.Env.Get(noAutoUpdate))
	}
}
