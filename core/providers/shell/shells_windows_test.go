//go:build windows

package shell

import (
	"context"
	"testing"

	"moa/core/providers"
)

func TestLaunchPrefersPwshThenWindowsPowerShell(t *testing.T) {
	have := map[string]bool{"powershell": true, "cmd": true}
	p := fake(have)
	spec, err := p.Launch(context.Background(), providers.LaunchRequest{})
	if err != nil || spec.Binary.Path != "powershell" || len(spec.Args) != 1 || spec.Args[0] != "-NoLogo" {
		t.Fatalf("got %+v %v", spec, err)
	}
	have["pwsh"] = true
	if spec, _ = p.Launch(context.Background(), providers.LaunchRequest{}); spec.Binary.Path != "pwsh" {
		t.Fatalf("pwsh not preferred: %+v", spec)
	}
}
