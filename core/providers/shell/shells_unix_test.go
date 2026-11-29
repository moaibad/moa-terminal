//go:build !windows

package shell

import (
	"context"
	"testing"

	"moa/core/providers"
)

func TestLaunchPrefersTheUsersLoginShell(t *testing.T) {
	t.Setenv("SHELL", "/opt/homebrew/bin/fish")
	// fish is what $SHELL says, so it wins even though zsh is there too.
	spec, err := fake(map[string]bool{"fish": true, "zsh": true}).
		Launch(context.Background(), providers.LaunchRequest{})
	if err != nil || spec.Binary.Path != "fish" {
		t.Fatalf("got %+v %v", spec, err)
	}
	if len(spec.Args) != 0 {
		t.Errorf("a PTY shell needs no arguments, got %q", spec.Args)
	}
}

func TestLaunchFallsBackToZshThenBashThenSh(t *testing.T) {
	t.Setenv("SHELL", "/opt/homebrew/bin/fish")
	for _, tc := range []struct {
		have map[string]bool
		want string
	}{
		{map[string]bool{"zsh": true, "bash": true, "sh": true}, "zsh"},
		{map[string]bool{"bash": true, "sh": true}, "bash"},
		{map[string]bool{"sh": true}, "sh"},
	} {
		spec, err := fake(tc.have).Launch(context.Background(), providers.LaunchRequest{})
		if err != nil || spec.Binary.Path != tc.want {
			t.Errorf("have %v: got %+v %v, want %s", tc.have, spec, err, tc.want)
		}
	}
}

func TestCandidatesWithoutShellEnv(t *testing.T) {
	// An app started by launchd has no $SHELL at all.
	t.Setenv("SHELL", "")
	got := candidates()
	if len(got) != 3 || got[0].name != "zsh" || got[1].name != "bash" || got[2].name != "sh" {
		t.Fatalf("got %+v", got)
	}
}

func TestCandidatesDoNotRepeatTheLoginShell(t *testing.T) {
	t.Setenv("SHELL", "/bin/zsh")
	got := candidates()
	if len(got) != 3 || got[0].name != "zsh" {
		t.Fatalf("got %+v", got)
	}
	for _, c := range got[1:] {
		if c.name == "zsh" {
			t.Fatalf("zsh listed twice: %+v", got)
		}
	}
}
