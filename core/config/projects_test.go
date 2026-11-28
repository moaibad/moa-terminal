package config

import (
	"os"
	"path/filepath"
	"testing"

	"moa/core/home"
)

func TestAddProject(t *testing.T) {
	root := t.TempDir()
	p := home.Paths{Root: root}
	code := filepath.Join(root, "code")
	app := filepath.Join(code, "My App")
	other := filepath.Join(root, "elsewhere")
	_ = os.MkdirAll(app, 0o755)
	_ = os.MkdirAll(other, 0o755)
	_ = os.MkdirAll(p.Config(), 0o755)
	_ = os.WriteFile(p.DeviceFile(), []byte(`{"codeRoot":`+quote(code)+`}`), 0o644)

	id, err := AddProject(p, app)
	if err != nil || id != "my-app" {
		t.Fatalf("id %q err %v", id, err)
	}
	again, _ := AddProject(p, app)
	if again != "my-app" {
		t.Fatalf("duplicate add gave %q", again)
	}
	id2, err := AddProject(p, other)
	if err != nil || id2 != "elsewhere" {
		t.Fatalf("id2 %q err %v", id2, err)
	}
	c := Load(p, nil)
	if len(c.Projects) != 2 || c.Projects[0].Path != "My App" || c.Projects[0].Dir != app || c.Projects[1].Path != other {
		t.Fatalf("projects: %+v", c.Projects)
	}
	if len(c.Profiles) != 3 {
		t.Fatalf("profiles lost: %+v", c.Profiles)
	}
	if _, err := AddProject(p, filepath.Join(root, "missing")); err == nil {
		t.Fatal("expected error for missing folder")
	}
}
