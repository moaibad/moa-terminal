package claude

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"moa/core/providers"
	"moa/proto"
)

func writeTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestListCommandsReadsCustomCommandsAndSkills(t *testing.T) {
	cfg := t.TempDir()
	proj := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)

	writeTestFile(t, filepath.Join(cfg, "commands", "deploy.md"), "---\ndescription: \"Ship it\"\nallowed-tools: Bash\n---\nRun the deploy.\n")
	writeTestFile(t, filepath.Join(cfg, "commands", "git", "squash.md"), "# Squash the branch\r\n\r\nDetails.\r\n")
	writeTestFile(t, filepath.Join(cfg, "commands", "notes.txt"), "not a command")
	writeTestFile(t, filepath.Join(cfg, "skills", "pdf", "SKILL.md"), "---\nname: pdf-tools\ndescription: >\n  Read and\n  fill PDFs\n---\nbody\n")
	writeTestFile(t, filepath.Join(cfg, "skills", "empty", "README.md"), "no skill file")
	writeTestFile(t, filepath.Join(proj, ".claude", "commands", "test.md"), "\n\nRun the tests\n")
	writeTestFile(t, filepath.Join(proj, ".claude", "skills", "lint", "SKILL.md"), "---\ndescription: Lint it\n---\n")

	p := New(providers.Deps{})
	list, err := p.ListCommands(context.Background(), providers.SessionRef{ProjectDir: proj})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]proto.CommandOption{}
	for _, c := range list {
		if _, dup := got[c.Name]; !dup {
			got[c.Name] = c
		}
	}
	want := map[string]proto.CommandOption{
		"deploy":     {Name: "deploy", Description: "Ship it", Source: "user"},
		"git:squash": {Name: "git:squash", Description: "Squash the branch", Source: "user"},
		"pdf-tools":  {Name: "pdf-tools", Description: "Read and fill PDFs", Source: "skill"},
		"test":       {Name: "test", Description: "Run the tests", Source: "project"},
		"lint":       {Name: "lint", Description: "Lint it", Source: "skill"},
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s = %+v, want %+v", name, got[name], w)
		}
	}
	for _, bad := range []string{"notes", "empty"} {
		if _, ok := got[bad]; ok {
			t.Errorf("%s should not be listed", bad)
		}
	}
	if got["clear"].Source != "built-in" || got["compact"].Source != "built-in" {
		t.Errorf("built-ins missing: %+v %+v", got["clear"], got["compact"])
	}
}

func TestListCommandsWithoutFolders(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(t.TempDir(), "missing"))
	p := New(providers.Deps{})
	list, err := p.ListCommands(context.Background(), providers.SessionRef{ProjectDir: filepath.Join(t.TempDir(), "gone")})
	if err != nil || len(list) != len(builtinCommands) {
		t.Fatalf("got %d commands, err %v", len(list), err)
	}
}

func TestReadFrontmatterUnterminated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.md")
	writeTestFile(t, path, "---\ndescription: never closed\n")
	fm, body := readFrontmatter(path)
	if fm["description"] != "" || firstLine(body) != "---" {
		t.Fatalf("fm %v body %q", fm, body)
	}
}
