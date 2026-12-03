package shell

import (
	"context"
	"errors"
	"testing"

	"moa/core/config"
	"moa/core/launcher"
	"moa/core/providers"
)

// fake resolves only the shells in have, the way a machine with some of them
// installed would.
func fake(have map[string]bool) *Provider {
	return New(providers.Deps{Resolve: func(name string) (launcher.Command, error) {
		if have[name] {
			return launcher.Command{Path: name}, nil
		}
		return launcher.Command{}, errors.New("not found")
	}})
}

func TestNoAgentCapabilities(t *testing.T) {
	p := fake(nil)
	if c := providers.Capabilities(p); c.Transcript || c.History || c.Models || c.Commands {
		t.Fatalf("a plain terminal has no agent capabilities: %+v", c)
	}
}

func TestFindReportsTheFirstErrorWhenNothingIsInstalled(t *testing.T) {
	if _, _, err := fake(nil).find(); err == nil {
		t.Fatal("want an error when no shell resolves")
	}
}

// A terminal profile's args[] and env{} are config.json's, like any other
// profile's: they used to be dropped here while every agent applied them.
func TestLaunchCarriesTheProfilesArgsAndEnv(t *testing.T) {
	p := fake(map[string]bool{"zsh": true, "bash": true, "sh": true, "pwsh": true, "powershell": true, "cmd": true})
	host := launcher.NewEnv([]string{"PATH=/usr/bin", "TERM=xterm-256color"})
	spec, err := p.Launch(context.Background(), providers.LaunchRequest{
		Env:     host,
		Profile: config.Profile{Args: []string{"-l"}, Env: map[string]string{"ZDOTDIR": "/z", "TERM": "dumb"}},
	})
	if err != nil {
		t.Fatalf("launch: %v", err)
	}
	if n := len(spec.Args); n == 0 || spec.Args[n-1] != "-l" {
		t.Fatalf("the profile's arguments come last, got %q", spec.Args)
	}
	if got := spec.Env.Get("ZDOTDIR"); got != "/z" {
		t.Fatalf("ZDOTDIR = %q, want /z", got)
	}
	if got := spec.Env.Get("TERM"); got != "dumb" {
		t.Fatalf("a profile overrides the session's own value: TERM = %q, want dumb", got)
	}
	if got := spec.Env.Get("PATH"); got != "/usr/bin" {
		t.Fatalf("the session's environment survives: PATH = %q", got)
	}
	if got := host.Get("TERM"); got != "xterm-256color" {
		t.Fatalf("the session's environment was written into: TERM = %q", got)
	}
}
