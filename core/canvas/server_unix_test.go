//go:build !windows

package canvas

import (
	"os"
	"path/filepath"
	"testing"
)

// A link out of the canvas folder is the one way a read confined to a root
// can still leave it, and the reason the server opens through os.Root.
func TestServerRefusesALinkOutOfTheFolder(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.html")
	if err := os.WriteFile(secret, []byte("<title>secret</title>"), 0o600); err != nil {
		t.Fatal(err)
	}
	write(t, root, "deck/01-page/a.html", frame("Alpha", "", ""))
	if err := os.Symlink(secret, filepath.Join(root, "deck", "01-page", "link.html")); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "deck", "out")); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}

	s, err := Start(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, path := range []string{"/deck/01-page/link.html", "/deck/out/secret.html"} {
		resp, body := get(t, s.Origin()+path)
		if resp.StatusCode != 404 {
			t.Errorf("GET %s = %d, want 404 (body %q)", path, resp.StatusCode, body)
		}
	}
	// And the scan must not show it as a frame either.
	c, err := Read(root, "deck")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range c.Pages {
		for _, f := range p.Frames {
			if f.Name == "link.html" {
				t.Error("a link out of the folder was listed as a frame")
			}
		}
	}
}
