package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moa/core/home"
)

func TestDefaultsCreatedAndLoaded(t *testing.T) {
	p := home.Paths{Root: t.TempDir()}
	c := Load(p, nil)
	if len(c.Errors) != 0 {
		t.Fatalf("errors: %v", c.Errors)
	}
	if len(c.Profiles) != 3 || c.Profiles[0].Provider != "claude" || !c.Profiles[0].SkipPermissions {
		t.Fatalf("profiles: %+v", c.Profiles)
	}
	if c.DefaultView != "chat" || c.RingBufferBytes != defaultRingBuffer {
		t.Fatalf("defaults: %+v", c)
	}
}

func TestProjectsEnvAndErrors(t *testing.T) {
	root := t.TempDir()
	p := home.Paths{Root: root}
	code := filepath.Join(root, "code")
	_ = os.MkdirAll(filepath.Join(code, "okanote"), 0o755)
	_ = os.MkdirAll(p.Config(), 0o755)
	_ = os.WriteFile(p.DeviceFile(), []byte(`{"codeRoot":`+quote(code)+`}`), 0o644)
	_ = os.WriteFile(p.ConfigFile(), []byte(`{
  "projects":[{"id":"ok","name":"OkaNote","path":"okanote"},{"id":"gone","path":"nope"},{"id":"ok","path":"dup"}],
  "profiles":[{"id":"c","provider":"claude","skipPermissions":false,"env":{"KEY":"${env:SECRET}-x"}}]
}`), 0o644)
	c := Load(p, func(k string) string {
		if k == "SECRET" {
			return "s3"
		}
		return ""
	})
	// two real projects + the built-in "No project" entry (last)
	if len(c.Projects) != 3 || !c.Projects[2].Scratch || c.Projects[2].ID != ScratchID {
		t.Fatalf("projects: %+v", c.Projects)
	}
	if c.Projects[2].Dir != filepath.Join(root, "scratch") || c.Projects[2].Missing {
		t.Fatalf("scratch: %+v", c.Projects[2])
	}
	if c.Projects[0].Missing || !c.Projects[1].Missing {
		t.Fatalf("missing flags: %+v", c.Projects)
	}
	if c.Projects[0].Dir != filepath.Join(code, "okanote") {
		t.Fatalf("dir: %s", c.Projects[0].Dir)
	}
	if len(c.Errors) != 1 || !strings.Contains(c.Errors[0], "duplicate") {
		t.Fatalf("errors: %v", c.Errors)
	}
	if c.Profiles[0].SkipPermissions || c.Profiles[0].Env["KEY"] != "s3-x" {
		t.Fatalf("profile: %+v", c.Profiles[0])
	}
}

func TestScratchDirOverrideAndReservedID(t *testing.T) {
	root := t.TempDir()
	p := home.Paths{Root: root}
	custom := filepath.Join(root, "my-scratch")
	_ = os.MkdirAll(p.Config(), 0o755)
	_ = os.WriteFile(p.ConfigFile(), []byte(`{"scratchDir":`+quote(custom)+`,"projects":[{"id":"_scratch","path":"x"}]}`), 0o644)
	c := Load(p, nil)
	if len(c.Projects) != 1 || c.Projects[0].Dir != custom || c.Projects[0].Missing {
		t.Fatalf("projects: %+v", c.Projects)
	}
	if len(c.Errors) != 1 {
		t.Fatalf("reserved id should be rejected: %v", c.Errors)
	}
}

func TestSyntaxErrorHasLine(t *testing.T) {
	p := home.Paths{Root: t.TempDir()}
	_ = os.MkdirAll(p.Config(), 0o755)
	_ = os.WriteFile(p.ConfigFile(), []byte("{\n  \"projects\": [\n  ,\n]}"), 0o644)
	c := Load(p, nil)
	if len(c.Errors) == 0 || !strings.Contains(c.Errors[0], "line 3") {
		t.Fatalf("errors: %v", c.Errors)
	}
}

func quote(s string) string { return `"` + strings.ReplaceAll(s, `\`, `\\`) + `"` }

// A plain terminal without a project starts in the home folder, with the
// built-in terminal profile; neither is listed with the user's own.
func TestHomeProjectAndTerminalProfile(t *testing.T) {
	var c Config
	if p, ok := c.Project(HomeID); !ok || p.Dir == "" || p.Scratch {
		t.Fatalf("home project: %+v %v", p, ok)
	}
	if p, ok := c.Profile(TerminalProfileID); !ok || p.Provider != "shell" {
		t.Fatalf("terminal profile: %+v %v", p, ok)
	}
	c.Profiles = []Profile{{ID: TerminalProfileID, Name: "Mine", Provider: "shell"}}
	if p, _ := c.Profile(TerminalProfileID); p.Name != "Mine" {
		t.Fatal("a configured terminal profile must win")
	}
}
