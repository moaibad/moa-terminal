package agy

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"time"

	"moa/core/footprint"
	"moa/core/launcher"
)

// agy has no flag, setting or env var for an extra system prompt (IDEAS.md),
// so moa's agent kit reaches it through agy's own plugin system: a plugin
// "moa" whose one rule points at `moa_daemon guide`. A pointer, not a copy,
// so it never goes stale, and it names no path, so a dev and a stable moa
// share it. The rule only applies while MOA_SESSION_ID is set: an agy
// session outside moa reads it and does nothing (verified 2026-11-30: with
// the variable agy followed the rule, without it it did not).
//
// It is installed with `agy plugin install` and recorded in moa's footprint
// manifest, so `moa_daemon uninstall` takes it away with `agy plugin
// uninstall`. agy keeps a plugin the user disabled disabled across a
// reinstall, and one the user uninstalled is not put back.

const pluginName = "moa"

const pluginManifest = `{
  "name": "moa",
  "description": "Tells agy, in a tab of moa, what moa lets it do (moa_daemon guide). Only applies when MOA_SESSION_ID is set.",
  "version": "1.0.0",
  "author": {"name": "moa"}
}
`

const pluginRule = `# moa

This applies only when the environment variable MOA_SESSION_ID is set: you
are then running in a tab of moa, a desktop app that holds agent sessions and
shows the user a Browser pane beside you. When it is not set, ignore this file.

In a moa tab, run ` + "`moa_daemon guide`" + ` before you start (when it is not on your
PATH, the program's full path is in the MOA_DAEMON environment variable), and
use what it describes, such as driving the user's Browser pane, rather than
saying you have no tool for it.
`

// pluginsDir is where agy installs plugins.
func pluginsDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".gemini", "config", "plugins")
}

// ensurePlugin makes sure agy has moa's plugin, current. It runs before an
// agy tab starts (agy reads its rules then) and costs two small reads when
// nothing changed. Failing only logs: the tab still starts, as before.
func (p *Provider) ensurePlugin(ctx context.Context) {
	p.pluginMu.Lock()
	defer p.pluginMu.Unlock()
	// Without moa_daemon there is nothing for the rule to point at: a
	// provider built in a test, which must never touch the real ~/.gemini.
	if p.pluginOK || p.deps.DaemonExe == "" {
		return
	}
	installed := filepath.Join(pluginsDir(), pluginName)
	fp := footprint.Open(p.deps.Paths)
	if same(filepath.Join(installed, "plugin.json"), pluginManifest) && same(filepath.Join(installed, "rules", "AGENTS.md"), pluginRule) {
		p.pluginOK = fp.Record(footprint.Entry{Kind: footprint.KindAgyPlugin, Name: pluginName, Path: installed}) == nil
		return
	}
	if _, err := os.Stat(installed); err != nil && fp.Has(footprint.KindAgyPlugin, pluginName) {
		// moa installed it once and it is gone: the user uninstalled it.
		p.pluginOK = true
		return
	}
	if err := p.installPlugin(ctx); err != nil {
		if p.deps.Log != nil {
			p.deps.Log.Warn("agy plugin not installed; agy tabs won't know moa's commands", "err", err)
		}
		return
	}
	p.pluginOK = fp.Record(footprint.Entry{Kind: footprint.KindAgyPlugin, Name: pluginName, Path: installed}) == nil
}

// installPlugin writes the plugin into moa's state folder and has agy
// install it from there (agy copies it; a reinstall replaces it).
func (p *Provider) installPlugin(ctx context.Context) error {
	src := filepath.Join(p.deps.Paths.State(), "agy-plugin", pluginName)
	if err := os.MkdirAll(filepath.Join(src, "rules"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(src, "plugin.json"), []byte(pluginManifest), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(src, "rules", "AGENTS.md"), []byte(pluginRule), 0o644); err != nil {
		return err
	}
	bin, err := p.deps.Resolve("agy")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	home, _ := os.UserHomeDir()
	cmd := launcher.Exec(ctx, bin, []string{"plugin", "install", src}, p.env(), home)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := launcher.Run(cmd); err != nil {
		return &installError{err: err, out: out.String()}
	}
	return nil
}

type installError struct {
	err error
	out string
}

func (e *installError) Error() string { return "agy plugin install: " + e.err.Error() + ": " + e.out }

func same(path, want string) bool {
	b, err := os.ReadFile(path)
	return err == nil && string(b) == want
}
