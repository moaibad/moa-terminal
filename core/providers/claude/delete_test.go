package claude

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"moa/core/providers"
)

func TestRenameHistory(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)
	project := `D:\Code\demo`
	dir := filepath.Join(cfg, "projects", encodeProjectDir(project))
	id := "0bae5987-a2cd-49e7-bb81-1e5ce8d0ebcb"
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(fixture), 0o644)

	p := New(providers.Deps{})
	if err := p.RenameHistory(context.Background(), project, id, "  Login fix\n", nil); err != nil {
		t.Fatal(err)
	}
	list, err := p.ListHistory(context.Background(), project)
	if err != nil || len(list) != 1 || list[0].Title != "Login fix" {
		t.Fatalf("list %+v err %v", list, err)
	}
	if err := p.RenameHistory(context.Background(), project, id, " ", nil); err == nil {
		t.Fatal("empty title must be refused")
	}
}

func TestDeleteHistory(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)
	project := `D:\Code\demo`
	dir := filepath.Join(cfg, "projects", encodeProjectDir(project))
	id := "0bae5987-a2cd-49e7-bb81-1e5ce8d0ebcb"
	_ = os.MkdirAll(filepath.Join(dir, id), 0o755)
	_ = os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(fixture), 0o644)
	keep := filepath.Join(dir, "other.jsonl")
	_ = os.WriteFile(keep, []byte(fixture), 0o644)

	p := New(providers.Deps{})
	if err := p.DeleteHistory(context.Background(), project, `..\other`); err == nil {
		t.Fatal("path-like id must be refused")
	}
	if err := p.DeleteHistory(context.Background(), project, id); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, id+".jsonl")); !os.IsNotExist(err) {
		t.Fatal("transcript still there")
	}
	if _, err := os.Stat(filepath.Join(dir, id)); !os.IsNotExist(err) {
		t.Fatal("side folder still there")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatal("other conversation was touched")
	}
	if err := p.DeleteHistory(context.Background(), project, id); err == nil {
		t.Fatal("second delete should report not found")
	}
}
