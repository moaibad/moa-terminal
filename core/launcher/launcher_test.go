package launcher

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestUnwrapNpmShimToExe(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows shims")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "node_modules", "@anthropic-ai", "claude-code", "bin", "claude.exe")
	_ = os.MkdirAll(filepath.Dir(exe), 0o755)
	_ = os.WriteFile(exe, []byte("MZ"), 0o755)
	shim, _ := os.ReadFile(filepath.Join("testdata", "claude.cmd"))
	_ = os.WriteFile(filepath.Join(dir, "claude.cmd"), shim, 0o644)

	env := NewEnv([]string{"Path=" + dir, "PATHEXT=.COM;.EXE;.BAT;.CMD"})
	c, err := Resolve("claude", "", env)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(c.Path, exe) || len(c.Prefix) != 0 {
		t.Fatalf("got %+v", c)
	}
}

func TestUnwrapJsShimUsesNode(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows shims")
	}
	dir := t.TempDir()
	js := filepath.Join(dir, "node_modules", "pkg", "cli.js")
	_ = os.MkdirAll(filepath.Dir(js), 0o755)
	_ = os.WriteFile(js, []byte("//"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "tool.cmd"), []byte("@ECHO off\r\n\"%dp0%\\node_modules\\pkg\\cli.js\" %*\r\n"), 0o644)
	c := unwrapShim(filepath.Join(dir, "tool.cmd"))
	if c.Path != "node" || len(c.Prefix) != 1 || !strings.EqualFold(c.Prefix[0], js) {
		t.Fatalf("got %+v", c)
	}
}

func TestOverrideAndNotFound(t *testing.T) {
	env := NewEnv([]string{"PATH=" + t.TempDir()})
	if _, err := Resolve("definitely-not-here", "", env); err == nil {
		t.Fatal("expected not found")
	}
	c, err := Resolve("x", `C:\custom\x.exe`, env)
	if err != nil || c.Path != `C:\custom\x.exe` {
		t.Fatalf("override: %+v %v", c, err)
	}
}

func TestEnvCaseInsensitive(t *testing.T) {
	e := NewEnv([]string{"Path=a", "=C:=C:\\"})
	if e.Get("PATH") != "a" {
		t.Fatal("case-insensitive get")
	}
	e.Set("PATH", "b")
	if l := e.List(); len(l) != 1 || l[0] != "Path=b" {
		t.Fatalf("list: %v", l)
	}
}
