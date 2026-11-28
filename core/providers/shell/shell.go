// Package shell is a plain terminal tab (no agent): a shell in a project's
// folder or the user's home, for commands like `npm run dev`. It has none of
// the optional capabilities, so its tab is the terminal alone.
package shell

import (
	"context"

	"moa/core/launcher"
	"moa/core/providers"
)

// shells are tried in order: PowerShell 7 when installed, else the Windows
// PowerShell every Windows has. A device.json binary override for "pwsh"
// or "powershell" picks another one.
var shells = []struct {
	name string
	args []string
}{
	{"pwsh", []string{"-NoLogo"}},
	{"powershell", []string{"-NoLogo"}},
	{"cmd", nil},
}

type Provider struct{ deps providers.Deps }

func New(d providers.Deps) *Provider { return &Provider{deps: d} }

func (p *Provider) ID() string { return "shell" }

func (p *Provider) Launch(_ context.Context, req providers.LaunchRequest) (providers.LaunchSpec, error) {
	bin, args, err := p.find()
	if err != nil {
		return providers.LaunchSpec{}, err
	}
	return providers.LaunchSpec{Binary: bin, Args: args, Env: req.Env}, nil
}

func (p *Provider) find() (launcher.Command, []string, error) {
	var first error
	for _, s := range shells {
		bin, err := p.deps.Resolve(s.name)
		if err == nil {
			return bin, append([]string{}, s.args...), nil
		}
		if first == nil {
			first = err
		}
	}
	return launcher.Command{}, nil, first
}

// EncodeText types a line and runs it.
func (p *Provider) EncodeText(text string) []byte { return []byte(text + "\r") }

// InterruptKeys stops the running command (Ctrl+C), not the shell.
func (p *Provider) InterruptKeys() []byte { return []byte{0x03} }
