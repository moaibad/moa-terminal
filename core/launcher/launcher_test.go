package launcher

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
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
	nodeDir := t.TempDir()
	node := filepath.Join(nodeDir, "node.exe")
	_ = os.WriteFile(node, []byte("MZ"), 0o755)
	env := NewEnv([]string{"PATH=.;" + nodeDir, "PATHEXT=.COM;.EXE"})
	c := unwrapShim(filepath.Join(dir, "tool.cmd"), env)
	// Never a bare "node": it would be looked up in the project folder.
	if !strings.EqualFold(c.Path, node) || len(c.Prefix) != 1 || !strings.EqualFold(c.Prefix[0], js) {
		t.Fatalf("got %+v", c)
	}
}

// The standard npm shim names "%dp0%\node.exe" first; that is the
// interpreter, and the extensionless script after it is the program.
func TestUnwrapStandardShimNextToNode(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows shims")
	}
	dir := t.TempDir()
	node := filepath.Join(dir, "node.exe")
	_ = os.WriteFile(node, []byte("MZ"), 0o755)
	script := filepath.Join(dir, "node_modules", "pkg", "bin", "tool")
	_ = os.MkdirAll(filepath.Dir(script), 0o755)
	_ = os.WriteFile(script, []byte("#!/usr/bin/env node"), 0o644)
	shim, _ := os.ReadFile(filepath.Join("testdata", "tool.cmd"))
	_ = os.WriteFile(filepath.Join(dir, "tool.cmd"), shim, 0o644)

	c := unwrapShim(filepath.Join(dir, "tool.cmd"), NewEnv(nil))
	if !strings.EqualFold(c.Path, node) || len(c.Prefix) != 1 || !strings.EqualFold(c.Prefix[0], script) {
		t.Fatalf("got %+v", c)
	}
}

// Without any node on an absolute PATH entry the shim runs through cmd.exe
// rather than through a node found relative to the project.
func TestUnwrapShimWithoutNodeFallsBackToCmd(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows shims")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "node_modules", "pkg", "bin", "tool")
	_ = os.MkdirAll(filepath.Dir(script), 0o755)
	_ = os.WriteFile(script, []byte("//"), 0o644)
	shim, _ := os.ReadFile(filepath.Join("testdata", "tool.cmd"))
	_ = os.WriteFile(filepath.Join(dir, "tool.cmd"), shim, 0o644)

	c := unwrapShim(filepath.Join(dir, "tool.cmd"), NewEnv([]string{"PATH=."}))
	if !strings.EqualFold(filepath.Base(c.Path), "cmd.exe") || !filepath.IsAbs(c.Path) {
		t.Fatalf("got %+v", c)
	}
}

func TestExecKillsTreeOnTimeout(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows process tree")
	}
	// The grandchild (ping) inherits stdout; without WaitDelay and a tree
	// kill, Run would block until it ends on its own (~30 s).
	for name, run := range map[string]func(*exec.Cmd) error{"plain": (*exec.Cmd).Run, "job": Run} {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		cmd := Exec(ctx, Command{Path: `C:\Windows\System32\cmd.exe`}, []string{"/d", "/c", "ping -n 30 127.0.0.1"}, NewEnv(os.Environ()), "")
		var out bytes.Buffer
		cmd.Stdout = &out
		start := time.Now()
		_ = run(cmd)
		cancel()
		if d := time.Since(start); d > 10*time.Second {
			t.Fatalf("%s: Run took %v", name, d)
		}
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

// A nameless entry is skipped on every platform: Windows puts pseudo
// variables like "=C:=C:\" in a process environment.
func TestEnvSkipsNamelessEntries(t *testing.T) {
	e := NewEnv([]string{"PATH=a", "=C:=C:\\", "novalue"})
	if l := e.List(); len(l) != 1 || l[0] != "PATH=a" {
		t.Fatalf("list: %v", l)
	}
}
