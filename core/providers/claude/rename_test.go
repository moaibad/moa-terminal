package claude

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moa/core/providers"
)

func renameFixture(t *testing.T) (project, id, file string) {
	cfg := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)
	project = `D:\Code\demo`
	id = "0bae5987-a2cd-49e7-bb81-1e5ce8d0ebcb"
	dir := filepath.Join(cfg, "projects", encodeProjectDir(project))
	_ = os.MkdirAll(dir, 0o755)
	file = filepath.Join(dir, id+".jsonl")
	_ = os.WriteFile(file, []byte(fixture), 0o644)
	return
}

func TestRenameOpenIdleTabTypesRename(t *testing.T) {
	project, id, file := renameFixture(t)
	var typed strings.Builder
	open := &providers.OpenSession{
		Busy: func() bool { return false },
		Tail: func() []byte { return []byte("❯ ") },
		Write: func(b []byte) error {
			typed.Write(b)
			if string(b) == "\r" { // what claude's /rename does
				f, _ := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0o644)
				_, _ = f.WriteString(`{"type":"custom-title","customTitle":"Login fix","sessionId":"` + id + `"}` + "\n")
				f.Close()
			}
			return nil
		},
	}
	p := New(providers.Deps{})
	if err := p.RenameHistory(context.Background(), project, id, "Login\nfix", open); err != nil {
		t.Fatal(err)
	}
	if typed.String() != "/rename Login fix\r" {
		t.Fatalf("typed %q", typed.String())
	}
	b, _ := os.ReadFile(file)
	if n := strings.Count(string(b), `"customTitle":"Login fix"`); n != 1 {
		t.Fatalf("%d title records", n)
	}
}

func TestRenameBusyTabAppendsRecord(t *testing.T) {
	project, id, file := renameFixture(t)
	wrote := false
	open := &providers.OpenSession{
		Busy:  func() bool { return true },
		Tail:  func() []byte { return nil },
		Write: func([]byte) error { wrote = true; return nil },
	}
	p := New(providers.Deps{})
	if err := p.RenameHistory(context.Background(), project, id, "Busy rename", open); err != nil {
		t.Fatal(err)
	}
	if wrote {
		t.Fatal("typed into a busy tab")
	}
	if title, _ := scanTitle(file); title != "Busy rename" {
		t.Fatal(title)
	}
}
