package files

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"moa/proto"
)

func change(t *testing.T, root, kind, p, name string) proto.FileChanged {
	t.Helper()
	out, err := Change(root, proto.FilesChange{Change: kind, Path: p, Name: name})
	if err != nil {
		t.Fatalf("%s %q %q: %v", kind, p, name, err)
	}
	return out
}

func TestChangeMakesRenamesCopiesAndRemoves(t *testing.T) {
	root := t.TempDir()
	tree(t, root, "core/files/list.go")

	if got := change(t, root, proto.FileNewFolder, "core", "git").Path; got != "core/git" {
		t.Fatalf("new folder landed at %q", got)
	}
	if got := change(t, root, proto.FileNewFile, "core/git", "status.go").Path; got != "core/git/status.go" {
		t.Fatalf("new file landed at %q", got)
	}
	if got := change(t, root, proto.FileRename, "core/git/status.go", "state.go").Path; got != "core/git/state.go" {
		t.Fatalf("rename landed at %q", got)
	}
	if got := change(t, root, proto.FileDuplicate, "core/files/list.go", "").Path; got != "core/files/list copy.go" {
		t.Fatalf("copy landed at %q", got)
	}
	// A second copy gets a number rather than overwriting the first.
	if got := change(t, root, proto.FileDuplicate, "core/files/list.go", "").Path; got != "core/files/list copy 2.go" {
		t.Fatalf("second copy landed at %q", got)
	}
	change(t, root, proto.FileDelete, "core/git", "")
	if _, err := os.Stat(filepath.Join(root, "core", "git")); !os.IsNotExist(err) {
		t.Fatal("the folder is still there")
	}
}

func TestChangeRefusesWhatWouldSurprise(t *testing.T) {
	root := t.TempDir()
	tree(t, root, "a.go", "b.go")
	for _, c := range []proto.FilesChange{
		{Change: proto.FileNewFile, Path: "", Name: "a.go"},       // already there
		{Change: proto.FileRename, Path: "a.go", Name: "b.go"},    // would replace b.go
		{Change: proto.FileRename, Path: "a.go", Name: "../a.go"}, // out of the folder
		{Change: proto.FileNewFile, Path: "", Name: "sub/c.go"},   // a path, not a name
		{Change: proto.FileDelete, Path: ""},                      // the project folder itself
		{Change: proto.FileRename, Path: "", Name: "other"},       // likewise
		{Change: "explode", Path: "a.go"},                         // not a change at all
	} {
		if _, err := Change(root, c); err == nil {
			t.Errorf("%s %q %q was allowed", c.Change, c.Path, c.Name)
		}
	}
	// b.go must still be b.go, untouched by the rename that was refused.
	if _, err := os.Stat(filepath.Join(root, "b.go")); err != nil {
		t.Fatalf("b.go: %v", err)
	}
}

func TestWriteRefusesAFileThatMovedOnUnlessForced(t *testing.T) {
	root := t.TempDir()
	abs := filepath.Join(root, "notes.md")
	if err := os.WriteFile(abs, []byte("one\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	read, err := Read(root, "notes.md", time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	// The agent in the tab edits the same file a moment later.
	time.Sleep(10 * time.Millisecond)
	if err := os.WriteFile(abs, []byte("the agent's work\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	_, err = Write(root, proto.FilesWrite{Path: "notes.md", Text: "mine\n", Unless: read.Modified})
	if !errors.Is(err, ErrChanged) {
		t.Fatalf("a stale save was not refused: %v", err)
	}
	if got, _ := os.ReadFile(abs); string(got) != "the agent's work\n" {
		t.Fatalf("the agent's work was overwritten: %q", got)
	}

	out, err := Write(root, proto.FilesWrite{Path: "notes.md", Text: "mine\n", Unless: read.Modified, Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(abs); string(got) != "mine\n" {
		t.Fatalf("force saved %q", got)
	}
	if out.Size != int64(len("mine\n")) {
		t.Errorf("size %d", out.Size)
	}
	// The write goes through a temporary file, which must not cost the
	// original its mode or leave itself behind.
	info, err := os.Stat(abs)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("mode %v %v", info.Mode().Perm(), err)
	}
	des, _ := os.ReadDir(root)
	if len(des) != 1 {
		t.Fatalf("the folder holds %d entries, want only notes.md", len(des))
	}
}

func TestStatCountsWhatADeleteWouldRemove(t *testing.T) {
	root := t.TempDir()
	tree(t, root, "core/files/dir.go", "core/files/list.go", "core/git/status.go")
	s, err := Stat(root, "core")
	if err != nil {
		t.Fatal(err)
	}
	if !s.Dir || s.Files != 3 || s.Folders != 2 {
		t.Fatalf("%+v", s)
	}
	f, err := Stat(root, "core/files/dir.go")
	if err != nil || f.Dir || f.Size == 0 {
		t.Fatalf("%+v %v", f, err)
	}
}
