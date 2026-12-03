package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"moa/proto"
)

func tree(t *testing.T, root string, paths ...string) {
	t.Helper()
	for _, p := range paths {
		abs := filepath.Join(root, filepath.FromSlash(p))
		if strings.HasSuffix(p, "/") {
			if err := os.MkdirAll(abs, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte("package x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func names(l proto.DirListing) []string {
	out := make([]string, len(l.Entries))
	for i, e := range l.Entries {
		out[i] = e.Name
	}
	return out
}

func TestDirPutsFoldersFirstAndHidesTheRepository(t *testing.T) {
	root := t.TempDir()
	tree(t, root, ".git/", "zoo/", "core/", "AGENTS.md", "go.mod")
	l, err := Dir(root, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(names(l), " "); got != "core zoo AGENTS.md go.mod" {
		t.Fatalf("order was %q", got)
	}
	// .git is the Git tab's business; a file tree must not offer to rename it.
	for _, n := range names(l) {
		if n == ".git" {
			t.Fatal(".git was listed")
		}
	}
}

func TestDirCarriesWhatGitSaysAndRollsFoldersUp(t *testing.T) {
	root := t.TempDir()
	tree(t, root, "core/files/dir.go", "core/files/list.go", "docs/", "AGENTS.md")
	st := &Status{
		Letters: map[string]string{"core/files/dir.go": "A", "AGENTS.md": "M"},
		Ignored: map[string]bool{"docs": true},
	}
	top, err := Dir(root, "", st)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]proto.DirEntry{}
	for _, e := range top.Entries {
		by[e.Name] = e
	}
	// A change deep inside must show on the folder, or it hides when shut.
	if by["core"].Status != "M" {
		t.Errorf("core rolled up to %q, want M", by["core"].Status)
	}
	if by["AGENTS.md"].Status != "M" {
		t.Errorf("AGENTS.md is %q, want M", by["AGENTS.md"].Status)
	}
	if !by["docs"].Ignored {
		t.Error("docs should be marked ignored")
	}
	if by["docs"].Status != "" {
		t.Errorf("docs is %q, want no letter", by["docs"].Status)
	}
	in, err := Dir(root, "core/files", st)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range in.Entries {
		want := ""
		if e.Name == "dir.go" {
			want = "A"
		}
		if e.Status != want {
			t.Errorf("%s is %q, want %q", e.Name, e.Status, want)
		}
	}
}

func TestIgnoredFollowsACollapsedFolder(t *testing.T) {
	st := &Status{Ignored: map[string]bool{"node_modules": true}}
	if !st.ignores("node_modules/left-pad/index.js") {
		t.Error("a file inside an ignored folder should be ignored too")
	}
	if st.ignores("core/files/dir.go") {
		t.Error("an ordinary file was called ignored")
	}
}

func TestPorcelainReadsLettersAndSkipsTheOldPathOfARename(t *testing.T) {
	out := strings.Join([]string{
		" M core/files/module.go", "A  core/files/dir.go", "?? docs/features/files.md",
		"R  proto/files.go", "proto/old.go", "MM app/webpane/pane.go", "",
	}, "\x00")
	got := parsePorcelain(out)
	want := map[string]string{
		"core/files/module.go": "M", "core/files/dir.go": "A",
		"docs/features/files.md": "?", "proto/files.go": "R", "app/webpane/pane.go": "M",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for p, w := range want {
		if got[p] != w {
			t.Errorf("%s = %q, want %q", p, got[p], w)
		}
	}
	// The path a rename came from is a field of its own, not another entry.
	if _, ok := got["proto/old.go"]; ok {
		t.Error("the old path of a rename was taken for an entry")
	}
}

func TestReadTellsBinaryAndLongFilesApart(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "text.go"), []byte("package x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "blob.bin"), []byte{0x7f, 'E', 'L', 'F', 0, 1, 2}, 0o644); err != nil {
		t.Fatal(err)
	}
	big := make([]byte, proto.MaxRead+500)
	for i := range big {
		big[i] = 'a'
	}
	if err := os.WriteFile(filepath.Join(root, "big.txt"), big, 0o644); err != nil {
		t.Fatal(err)
	}

	c, err := Read(root, "text.go", time.Time{})
	if err != nil || c.Text != "package x\n" || c.Binary || c.Truncated {
		t.Fatalf("text: %+v %v", c, err)
	}
	if b, _ := Read(root, "blob.bin", time.Time{}); !b.Binary || b.Text != "" {
		t.Fatalf("blob: %+v", b)
	}
	l, _ := Read(root, "big.txt", time.Time{})
	if !l.Truncated || len(l.Text) != proto.MaxRead {
		t.Fatalf("big: truncated=%v len=%d", l.Truncated, len(l.Text))
	}
	// Polling an open file costs nothing while nobody has touched it.
	same, err := Read(root, "text.go", c.Modified)
	if err != nil || !same.Same || same.Text != "" {
		t.Fatalf("same: %+v %v", same, err)
	}
}
