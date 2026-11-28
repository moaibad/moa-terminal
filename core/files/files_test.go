package files

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"moa/proto"
)

func paths(es []proto.FileEntry) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Path
		if e.Dir {
			out[i] += "/"
		}
	}
	return out
}

func TestRank(t *testing.T) {
	es := []proto.FileEntry{
		{Path: "docs/PLAN.md"},
		{Path: "core/providers/api.go"},
		{Path: "core/providers", Dir: true},
		{Path: "ui/src/modules/chat/ChatView.svelte"},
		{Path: "ui/src/modules/chatbar/ChatBar.svelte"},
		{Path: "README.md"},
		{Path: "app/chat.go"},
	}
	cases := []struct {
		q    string
		want []string
	}{
		// Name prefix, then shorter path.
		{"chat", []string{"app/chat.go", "ui/src/modules/chat/ChatView.svelte", "ui/src/modules/chatbar/ChatBar.svelte"}},
		// Case-insensitive, and a name match beats a folder match.
		{"PROV", []string{"core/providers/", "core/providers/api.go"}},
		// Subsequence of the name (cbs = ChatBar.svelte) before one across the path.
		{"cbs", []string{"ui/src/modules/chatbar/ChatBar.svelte"}},
		{"dpm", []string{"docs/PLAN.md"}},
		{`core\prov`, []string{"core/providers/", "core/providers/api.go"}},
		{"zzz", []string{}},
	}
	for _, c := range cases {
		if got := paths(Rank(es, c.q, 50)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %v, want %v", c.q, got, c.want)
		}
	}
	if got := paths(Rank(es, "", 3)); !reflect.DeepEqual(got, []string{"README.md", "app/chat.go", "docs/PLAN.md"}) {
		t.Errorf("empty query: %v", got)
	}
}

func TestWithDirs(t *testing.T) {
	got := paths(withDirs([]string{"a/b/c.txt", "a/d.txt", "e.txt"}))
	want := []string{"a/", "a/b/", "a/b/c.txt", "a/d.txt", "e.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestListUsesGitIgnore(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	root := t.TempDir()
	for p, body := range map[string]string{".gitignore": "ignored/\n*.log\n", "src/a.go": "x", "ignored/b.go": "x", "c.log": "x", "my notes.txt": "x"} {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command(git, "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Skipf("git init: %v %s", err, out)
	}
	entries, how := List(context.Background(), root)
	if how != "git" {
		t.Fatalf("listed via %s", how)
	}
	want := []string{".gitignore", "my notes.txt", "src/", "src/a.go"}
	if got := paths(entries); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestWalkSkipsIgnoredFolders(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{
		"main.go", ".gitignore", "src/app.ts",
		"node_modules/x/index.js", ".git/config", ".venv/lib.py", ".hidden/secret",
		"dist/out.js", "build/a", "bin/b.exe", "obj/c", "vendor/d.go",
	} {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := paths(walk(root))
	want := []string{".gitignore", "main.go", "src/", "src/app.ts"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
