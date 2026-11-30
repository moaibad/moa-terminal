package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moa/core/footprint"
	"moa/core/home"
)

// A damaged record must never point uninstall at anything but a moa plugin.
func TestRemoveRecordedRefusesOtherPaths(t *testing.T) {
	dir := t.TempDir()
	keep := filepath.Join(dir, "projects", "important")
	if err := os.MkdirAll(keep, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{keep, "", filepath.Join(dir, "plugins", "swarm")} {
		if err := removeRecorded(p); err == nil {
			t.Errorf("removeRecorded(%q) was allowed", p)
		}
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatal("a folder outside moa's was removed")
	}
	plug := filepath.Join(dir, "plugins", "moa")
	_ = os.MkdirAll(plug, 0o755)
	if err := removeRecorded(plug); err != nil {
		t.Fatal(err)
	}
}

// A dev or test home leaves the agy plugin the main moa still uses, and
// never the installer's shortcut or app; its own folder always goes last.
func TestPlanForAnotherHome(t *testing.T) {
	h := t.TempDir()
	t.Setenv("USERPROFILE", h)
	t.Setenv("HOME", h)
	entry := footprint.Entry{Kind: footprint.KindAgyPlugin, Name: "moa", Path: filepath.Join(h, ".gemini", "config", "plugins", "moa")}
	if err := footprint.Open(mainHome()).Record(entry); err != nil {
		t.Fatal(err)
	}
	dev := home.Paths{Root: filepath.Join(h, ".moa", "dev")}
	if err := footprint.Open(dev).Record(entry); err != nil {
		t.Fatal(err)
	}
	plan, err := uninstallPlan(dev)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan) != 1 || plan[0].what != "moa's folder" || !strings.HasPrefix(plan[0].where, dev.Root) {
		t.Fatalf("plan for a dev home: %+v", plan)
	}
	main, err := uninstallPlan(mainHome())
	if err != nil {
		t.Fatal(err)
	}
	if main[0].what != `agy plugin "moa"` || main[len(main)-1].what != "moa's folder" {
		t.Fatalf("plan for the main home: %+v", main)
	}
}
