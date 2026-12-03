package files

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPathsStayInTheProjectFolder(t *testing.T) {
	root := t.TempDir()
	for _, bad := range []string{"..", "../x", "a/../../b", "/etc/passwd", "a\x00b", `C:\Windows`, "C:x"} {
		if _, _, err := resolve(root, bad); err == nil {
			t.Errorf("%q was let through", bad)
		}
	}
	for _, good := range []struct{ in, want string }{
		{"", ""}, {".", ""}, {"a", "a"}, {"./a", "a"}, {"a/b", "a/b"}, {"a/./b", "a/b"}, {"a//b", "a/b"},
	} {
		abs, clean, err := resolve(root, good.in)
		if err != nil {
			t.Fatalf("resolve(%q): %v", good.in, err)
		}
		if clean != good.want {
			t.Errorf("resolve(%q) cleaned to %q, want %q", good.in, clean, good.want)
		}
		if want := filepath.Join(root, filepath.FromSlash(good.want)); abs != want {
			t.Errorf("resolve(%q) = %q, want %q", good.in, abs, want)
		}
	}
}

func TestALinkOutOfTheFolderIsRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need a privilege on Windows")
	}
	root, outside := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	// The path is inside the folder by its spelling alone; what it points
	// at is not, and that is the one the guard has to look at.
	if _, _, err := resolve(root, "escape/secret"); err == nil {
		t.Fatal("a link out of the project folder was followed")
	}
	// A file that does not exist yet still resolves, through its parent.
	if _, _, err := resolve(root, "notyet.txt"); err != nil {
		t.Fatalf("a new file was refused: %v", err)
	}
}

func TestContainedTurnsAnAbsolutePathBack(t *testing.T) {
	root := t.TempDir()
	rel, err := Contained(root, filepath.Join(root, "a", "b.go"))
	if err != nil || rel != "a/b.go" {
		t.Fatalf("Contained = %q, %v", rel, err)
	}
	if _, err := Contained(root, filepath.Join(filepath.Dir(root), "elsewhere")); err == nil {
		t.Fatal("a path beside the folder was called contained")
	}
}

func TestANameIsANameAndNotAPath(t *testing.T) {
	for _, bad := range []string{"", "   ", ".", "..", "a/b", `a\b`, "a\x00b"} {
		if _, err := newName(bad); err == nil {
			t.Errorf("%q was accepted as a name", bad)
		}
	}
	if got, err := newName("  dir.go "); err != nil || got != "dir.go" {
		t.Fatalf("newName = %q, %v", got, err)
	}
}
