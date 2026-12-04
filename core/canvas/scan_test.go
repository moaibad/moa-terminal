package canvas

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// write makes a file and every folder above it.
func write(t *testing.T, root, rel, body string) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func frame(title, meta, body string) string {
	s := "<!doctype html><meta charset=\"utf-8\">"
	if title != "" {
		s += "<title>" + title + "</title>"
	}
	if meta != "" {
		s += `<meta name="moa-frame" content="` + meta + `">`
	}
	return s + "<link rel=stylesheet href=../tokens.css>" + body
}

func TestReadOrdersAndTitles(t *testing.T) {
	root := t.TempDir()
	write(t, root, "deck/02-second/b-beta.html", frame("Beta", "", ""))
	write(t, root, "deck/02-second/a-alpha.html", frame("Alpha", "900x600", ""))
	write(t, root, "deck/01-first/a-one.html", frame("", "", ""))
	write(t, root, "deck/tokens.css", ":root{}")

	c, err := Read(root, "deck")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Pages) != 2 {
		t.Fatalf("pages = %d, want 2: %+v", len(c.Pages), c.Pages)
	}
	if c.Pages[0].Name != "01-first" || c.Pages[1].Name != "02-second" {
		t.Fatalf("page order = %q, %q", c.Pages[0].Name, c.Pages[1].Name)
	}
	if got := c.Pages[0].Title; got != "First" {
		t.Errorf("page title = %q, want First", got)
	}
	second := c.Pages[1].Frames
	if len(second) != 2 || second[0].Name != "a-alpha.html" || second[1].Name != "b-beta.html" {
		t.Fatalf("frame order = %+v", second)
	}
	if second[0].Title != "Alpha" || second[0].W != 900 || second[0].H != 600 {
		t.Errorf("meta not read: %+v", second[0])
	}
	if second[1].W != defaultFrameW || second[1].H != defaultFrameH {
		t.Errorf("default size not used: %+v", second[1])
	}
	// No <title>: the name stands in, without its ordering prefix.
	if got := c.Pages[0].Frames[0].Title; got != "One" {
		t.Errorf("fallback title = %q, want One", got)
	}
	if c.Frames != 3 {
		t.Errorf("total frames = %d, want 3", c.Frames)
	}
	if c.Pages[1].Frames[0].Path != "deck/02-second/a-alpha.html" {
		t.Errorf("served path = %q", c.Pages[1].Frames[0].Path)
	}
}

func TestReadSkipsWhatIsNotADesign(t *testing.T) {
	root := t.TempDir()
	write(t, root, "deck/01-page/a.html", frame("Keep", "", ""))
	write(t, root, "deck/01-page/notes.md", "# notes")
	write(t, root, "deck/01-page/.hidden.html", frame("Hidden", "", ""))
	write(t, root, "deck/01-page/_draft.html", frame("Draft", "", ""))
	write(t, root, "deck/_scratch/a.html", frame("Scratch", "", ""))
	write(t, root, "deck/.git/config.html", frame("Git", "", ""))
	if err := os.MkdirAll(filepath.Join(root, "deck", "99-empty"), 0o755); err != nil {
		t.Fatal(err)
	}

	c, err := Read(root, "deck")
	if err != nil {
		t.Fatal(err)
	}
	// 99-empty is a page with nothing in it yet; _scratch and .git are not
	// pages at all.
	if len(c.Pages) != 2 || c.Pages[0].Name != "01-page" || c.Pages[1].Name != "99-empty" {
		t.Fatalf("pages = %+v", c.Pages)
	}
	if len(c.Pages[0].Frames) != 1 || c.Pages[0].Frames[0].Title != "Keep" {
		t.Fatalf("frames = %+v", c.Pages[0].Frames)
	}
	if len(c.Pages[1].Frames) != 0 {
		t.Errorf("empty page has frames: %+v", c.Pages[1].Frames)
	}
	if c.Frames != 1 {
		t.Errorf("total frames = %d, want 1", c.Frames)
	}
}

func TestReadHeadIsForgiving(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name, body   string
		wantTitle    string
		wantW, wantH int
	}{
		{"a-plain.html", frame("Plain", "", ""), "Plain", defaultFrameW, defaultFrameH},
		{"b-entities.html", frame("Files &amp; Git", "", ""), "Files & Git", defaultFrameW, defaultFrameH},
		{"c-spaced.html", "<title>\n  Two   words \n</title>", "Two words", defaultFrameW, defaultFrameH},
		{"d-upper.html", `<TITLE>Shout</TITLE><META NAME=moa-frame CONTENT=800x400>`, "Shout", 800, 400},
		{"e-times.html", frame("Times", "640×480", ""), "Times", 640, 480},
		{"f-silly.html", frame("Silly", "9x9", ""), "Silly", defaultFrameW, defaultFrameH},
		{"g-huge.html", frame("Huge", "99999x10", ""), "Huge", defaultFrameW, defaultFrameH},
		{"h-junk.html", frame("Junk", "wide", ""), "Junk", defaultFrameW, defaultFrameH},
		{"i-broken.html", "<title>Half", "Broken", defaultFrameW, defaultFrameH},
		{"j-empty.html", "", "Empty", defaultFrameW, defaultFrameH},
	}
	for _, c := range cases {
		write(t, root, "deck/01-page/"+c.name, c.body)
	}
	got, err := Read(root, "deck")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Pages) != 1 || len(got.Pages[0].Frames) != len(cases) {
		t.Fatalf("frames = %d, want %d", len(got.Pages[0].Frames), len(cases))
	}
	for i, want := range cases {
		f := got.Pages[0].Frames[i]
		if f.Name != want.name {
			t.Fatalf("frame %d = %q, want %q", i, f.Name, want.name)
		}
		if f.Title != want.wantTitle || f.W != want.wantW || f.H != want.wantH {
			t.Errorf("%s: title=%q w=%d h=%d; want %q %d %d", f.Name, f.Title, f.W, f.H, want.wantTitle, want.wantW, want.wantH)
		}
	}
}

func TestReadHeadStopsAtTheHead(t *testing.T) {
	root := t.TempDir()
	// A title past the first 64 KB is not looked for: a frame that big is
	// a document, and reading all of it on every board refresh is the cost
	// the limit exists to avoid.
	write(t, root, "deck/01-page/a.html", strings.Repeat("<!-- pad -->", headBytes/12+100)+"<title>Late</title>")
	c, err := Read(root, "deck")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Pages[0].Frames[0].Title; got != "A" {
		t.Errorf("title = %q, want the name fallback %q", got, "A")
	}
}

func TestReadable(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"04-files-and-git", "Files and git"},
		{"a-rail-panel.html", "Rail panel"},
		{"01b-sidebar.html", "Sidebar"},
		{"ui-shell.html", "Ui shell"},
		{"app-look.html", "App look"},
		{"plain", "Plain"},
		{"02-", "02"},
		{"--", "--"},
		{"", ""},
	} {
		if got := readable(c.in); got != c.want {
			t.Errorf("readable(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestListNewestFirst(t *testing.T) {
	root := t.TempDir()
	// Times are set by hand: the order must come from what the folder says,
	// not from the order a test happened to write its files in.
	newFrame := write(t, root, "newer/01-p/a.html", frame("New", "", ""))
	oldFrame := write(t, root, "older/01-p/a.html", frame("Old", "", ""))
	write(t, root, "empty/notes.txt", "x")
	if err := os.Mkdir(filepath.Join(root, "_skip"), 0o755); err != nil {
		t.Fatal(err)
	}
	touch(t, newFrame, "2026-03-01T00:00:00Z")
	touch(t, oldFrame, "2025-01-01T00:00:00Z")
	touch(t, filepath.Join(root, "empty"), "2024-01-01T00:00:00Z")

	list, err := List(root)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, c := range list {
		names = append(names, c.Name)
	}
	want := []string{"newer", "older", "empty"}
	if len(names) != len(want) {
		t.Fatalf("canvases = %v, want %v (_skip left out)", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("order = %v, want %v", names, want)
		}
	}
	for _, c := range list {
		switch c.Name {
		case "empty":
			if c.Frames != 0 {
				t.Errorf("empty canvas has %d frames", c.Frames)
			}
		case "newer":
			if c.Frames != 1 {
				t.Errorf("newer has %d frames, want 1", c.Frames)
			}
		}
	}
}

func TestListMissingRootIsNotAnError(t *testing.T) {
	list, err := List(filepath.Join(t.TempDir(), "nothing-here"))
	if err != nil || list != nil {
		t.Fatalf("List = %v, %v; want nil, nil", list, err)
	}
}

// touch sets a path's modification time, so ordering tests do not depend on
// how fast the machine running them is.
func touch(t *testing.T, path, rfc3339 string) {
	t.Helper()
	when, err := time.Parse(time.RFC3339, rfc3339)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
}
