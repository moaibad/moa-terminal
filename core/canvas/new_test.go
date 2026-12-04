package canvas

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moa/proto"
)

func newRoot(t *testing.T) (root string, st *State) {
	t.Helper()
	return filepath.Join(t.TempDir(), "canvas"), OpenState(t.TempDir())
}

func TestMakeCreatesACanvasAndItsFirstPage(t *testing.T) {
	root, st := newRoot(t)
	made, err := Make(root, st, "okanote", proto.CanvasNew{Title: "Files & Git"})
	if err != nil {
		t.Fatal(err)
	}
	if made.Canvas != "files-and-git" || made.Page != "01-files-and-git" {
		t.Fatalf("made = %+v", made)
	}
	if info, err := os.Stat(made.Dir); err != nil || !info.IsDir() {
		t.Fatalf("the folder to write frames into is not there: %v", err)
	}
	// moa writes no HTML: what a design looks like is not moa's business.
	entries, err := os.ReadDir(made.Dir)
	if err != nil || len(entries) != 0 {
		t.Errorf("the new page is not empty: %v %v", entries, err)
	}
	if got := st.CanvasFor("okanote"); got != "files-and-git" {
		t.Errorf("the project was not remembered: %q", got)
	}
}

func TestMakeRefusesASecondCanvasForTheSameProject(t *testing.T) {
	root, st := newRoot(t)
	if _, err := Make(root, st, "okanote", proto.CanvasNew{Title: "First"}); err != nil {
		t.Fatal(err)
	}
	write(t, root, "first/01-first/a.html", frame("A", "", ""))

	_, err := Make(root, st, "okanote", proto.CanvasNew{Title: "Second"})
	var already *Already
	if !errors.As(err, &already) {
		t.Fatalf("err = %v, want an Already", err)
	}
	if already.Canvas != "first" || already.Project != "okanote" || already.Frames != 1 {
		t.Errorf("Already = %+v", already)
	}
	// The message has to tell the agent what to do, not only what went wrong.
	for _, want := range []string{"Ask the user", "--separate", "first"} {
		if !strings.Contains(already.Error(), want) {
			t.Errorf("message %q is missing %q", already.Error(), want)
		}
	}

	// --separate is the way through, and it does not overwrite the first.
	made, err := Make(root, st, "okanote", proto.CanvasNew{Title: "Second", Separate: true})
	if err != nil {
		t.Fatal(err)
	}
	if made.Canvas != "second" {
		t.Errorf("made = %+v", made)
	}
}

func TestMakeAllowsASecondCanvasWithoutAProject(t *testing.T) {
	root, st := newRoot(t)
	for _, title := range []string{"One", "Two"} {
		if _, err := Make(root, st, "", proto.CanvasNew{Title: title}); err != nil {
			t.Fatalf("%s: %v", title, err)
		}
	}
}

func TestMakeForgetsACanvasDeletedByHand(t *testing.T) {
	root, st := newRoot(t)
	first, err := Make(root, st, "okanote", proto.CanvasNew{Title: "Gone"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, first.Canvas)); err != nil {
		t.Fatal(err)
	}
	// Deleting the folder must not leave the project unable to start again.
	if _, err := Make(root, st, "okanote", proto.CanvasNew{Title: "Again"}); err != nil {
		t.Fatalf("a project whose canvas was deleted was refused a new one: %v", err)
	}
}

func TestMakeNamesDoNotCollide(t *testing.T) {
	root, st := newRoot(t)
	var names []string
	for i := 0; i < 3; i++ {
		made, err := Make(root, st, "", proto.CanvasNew{Title: "Same Name"})
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, made.Canvas)
	}
	want := []string{"same-name", "same-name-2", "same-name-3"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("names = %v, want %v", names, want)
		}
	}
}

func TestMakePageNumbersFollowWhatIsThere(t *testing.T) {
	root, st := newRoot(t)
	made, err := Make(root, st, "moa", proto.CanvasNew{Title: "Shell"})
	if err != nil {
		t.Fatal(err)
	}
	// A page numbered by hand well past the others still comes first.
	if err := os.MkdirAll(filepath.Join(root, made.Canvas, "07-done-by-hand"), 0o755); err != nil {
		t.Fatal(err)
	}
	next, err := Make(root, st, "moa", proto.CanvasNew{Canvas: made.Canvas, Title: "Sidebar", Page: true})
	if err != nil {
		t.Fatal(err)
	}
	if next.Page != "08-sidebar" {
		t.Errorf("page = %q, want 08-sidebar", next.Page)
	}
	// Without a canvas named, the project's own is used.
	third, err := Make(root, st, "moa", proto.CanvasNew{Title: "Title bar", Page: true})
	if err != nil {
		t.Fatal(err)
	}
	if third.Canvas != made.Canvas || third.Page != "09-title-bar" {
		t.Errorf("third = %+v", third)
	}
}

func TestMakeRefusesNonsense(t *testing.T) {
	root, st := newRoot(t)
	cases := []struct {
		req  proto.CanvasNew
		want string
	}{
		{proto.CanvasNew{Title: "   "}, "a title is needed"},
		{proto.CanvasNew{Title: "Page", Page: true}, "--canvas NAME"},
		{proto.CanvasNew{Title: "Page", Page: true, Canvas: "../escape"}, "outside"},
		{proto.CanvasNew{Title: "Page", Page: true, Canvas: "not-there"}, "no canvas called"},
	}
	for _, c := range cases {
		_, err := Make(root, st, "", c.req)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: err = %v, want %q", c.req, err, c.want)
		}
	}
}

func TestSlug(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Files & Git", "files-and-git"},
		{"App look (themes)", "app-look-themes"},
		{"  Spaced  Out  ", "spaced-out"},
		{"C++ / Rust", "c-plus-plus-rust"},
		{"???", "canvas"},
		{strings.Repeat("a", 80), strings.Repeat("a", maxSlug)},
	} {
		if got := slug(c.in); got != c.want {
			t.Errorf("slug(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
