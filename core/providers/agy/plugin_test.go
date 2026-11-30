package agy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moa/core/footprint"
	"moa/core/home"
	"moa/core/launcher"
	"moa/core/providers"
)

// fakeHome points the user's home at a temp folder, so pluginsDir is there.
func fakeHome(t *testing.T) string {
	h := t.TempDir()
	t.Setenv("USERPROFILE", h)
	t.Setenv("HOME", h)
	return h
}

// noAgy fails the test if the plugin would be installed.
func noAgy(t *testing.T) func(string) (launcher.Command, error) {
	return func(string) (launcher.Command, error) {
		t.Error("agy was run to install the plugin")
		return launcher.Command{}, errors.New("no agy")
	}
}

func TestPluginRuleOnlyAppliesInMoa(t *testing.T) {
	for _, want := range []string{"MOA_SESSION_ID", "ignore this file", "moa_daemon guide", "MOA_DAEMON"} {
		if !strings.Contains(pluginRule, want) {
			t.Errorf("the rule lacks %q", want)
		}
	}
}

// A plugin already current is only recorded: agy isn't run.
func TestEnsurePluginCurrentOnlyRecords(t *testing.T) {
	h := fakeHome(t)
	dir := filepath.Join(h, ".gemini", "config", "plugins", pluginName)
	if err := os.MkdirAll(filepath.Join(dir, "rules"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(pluginManifest), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "rules", "AGENTS.md"), []byte(pluginRule), 0o644)
	paths := home.Paths{Root: t.TempDir()}
	p := New(providers.Deps{Paths: paths, Resolve: noAgy(t), DaemonExe: "moa_daemon"})
	p.ensurePlugin(context.Background())
	if !footprint.Open(paths).Has(footprint.KindAgyPlugin, pluginName) {
		t.Fatal("the plugin isn't recorded")
	}
}

// A plugin moa installed once and the user removed stays removed.
func TestEnsurePluginRespectsRemoval(t *testing.T) {
	fakeHome(t)
	paths := home.Paths{Root: t.TempDir()}
	if err := footprint.Open(paths).Record(footprint.Entry{Kind: footprint.KindAgyPlugin, Name: pluginName}); err != nil {
		t.Fatal(err)
	}
	p := New(providers.Deps{Paths: paths, Resolve: noAgy(t), DaemonExe: "moa_daemon"})
	p.ensurePlugin(context.Background())
}

// A provider without moa_daemon (every other test) never touches agy's
// plugins, even with none installed.
func TestEnsurePluginNeedsTheDaemon(t *testing.T) {
	fakeHome(t)
	p := New(providers.Deps{Paths: home.Paths{Root: t.TempDir()}, Resolve: noAgy(t)})
	p.ensurePlugin(context.Background())
}
