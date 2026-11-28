package shell

import (
	"context"
	"errors"
	"testing"

	"moa/core/launcher"
	"moa/core/providers"
)

func TestLaunchPrefersPwshThenWindowsPowerShell(t *testing.T) {
	have := map[string]bool{"powershell": true, "cmd": true}
	p := New(providers.Deps{Resolve: func(name string) (launcher.Command, error) {
		if have[name] {
			return launcher.Command{Path: name + ".exe"}, nil
		}
		return launcher.Command{}, errors.New("not found")
	}})
	spec, err := p.Launch(context.Background(), providers.LaunchRequest{})
	if err != nil || spec.Binary.Path != "powershell.exe" || len(spec.Args) != 1 || spec.Args[0] != "-NoLogo" {
		t.Fatalf("got %+v %v", spec, err)
	}
	have["pwsh"] = true
	if spec, _ = p.Launch(context.Background(), providers.LaunchRequest{}); spec.Binary.Path != "pwsh.exe" {
		t.Fatalf("pwsh not preferred: %+v", spec)
	}
	if c := providers.Capabilities(p); c.Transcript || c.History || c.Models || c.Commands {
		t.Fatalf("a plain terminal has no agent capabilities: %+v", c)
	}
}
