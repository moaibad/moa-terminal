// Package home resolves where moa keeps all of its files. Everything moa
// writes lives under one root (default ~/.moa) so nothing leaks into user
// projects or scattered AppData folders.
package home

import (
	"os"
	"path/filepath"
	"strings"
)

// Paths is the resolved layout under the moa root.
type Paths struct {
	Root string
}

// Resolve reads MOA_HOME, falling back to ~/.moa.
func Resolve() Paths {
	if v := strings.TrimSpace(os.Getenv("MOA_HOME")); v != "" {
		return Paths{Root: filepath.Clean(v)}
	}
	h, err := os.UserHomeDir()
	if err != nil {
		h = "."
	}
	return Paths{Root: filepath.Join(h, ".moa")}
}

func (p Paths) Bin() string        { return filepath.Join(p.Root, "bin") }
func (p Paths) Config() string     { return filepath.Join(p.Root, "config") }
func (p Paths) ConfigFile() string { return filepath.Join(p.Config(), "config.json") }
func (p Paths) DeviceFile() string { return filepath.Join(p.Root, "device.json") }
func (p Paths) State() string      { return filepath.Join(p.Root, "state") }
func (p Paths) DaemonFile() string { return filepath.Join(p.State(), "daemon.json") }
func (p Paths) LogFile() string    { return filepath.Join(p.State(), "daemon.log") }
func (p Paths) WebView() string    { return filepath.Join(p.State(), "webview") }

// ProviderConfig is the central, optional config folder for one provider
// (e.g. ~/.moa/config/claude).
func (p Paths) ProviderConfig(provider string) string { return filepath.Join(p.Config(), provider) }

// SessionState is scratch space for one moa session (generated settings etc.).
func (p Paths) SessionState(id string) string { return filepath.Join(p.State(), "sessions", id) }

// Canvas holds the design canvases: folders of HTML an agent writes and the
// window shows as a board. It sits beside config rather than under state
// because it is the user's own work and not moa's bookkeeping: it outlives
// any session, it can be a git repo of its own, and a state folder wiped to
// fix a daemon would take it with it.
func (p Paths) Canvas() string { return filepath.Join(p.Root, "canvas") }

// Attachments holds files the user attached in the chat bar; agents get it
// as an extra readable folder.
func (p Paths) Attachments() string { return filepath.Join(p.State(), "attachments") }

// Ensure creates the folders moa needs.
func (p Paths) Ensure() error {
	for _, d := range []string{p.Root, p.Config(), p.State(), filepath.Join(p.State(), "sessions")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}
