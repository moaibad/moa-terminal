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
