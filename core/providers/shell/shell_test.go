package shell

import (
	"errors"
	"testing"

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
