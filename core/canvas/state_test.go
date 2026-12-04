package canvas

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStateRemembersAndForgets(t *testing.T) {
	dir := t.TempDir()
	s := OpenState(dir)
	if got := s.CanvasFor("okanote"); got != "" {
		t.Fatalf("a fresh state knew %q", got)
	}
	s.Remember("okanote", "okanote-design")
	s.Remember("moa", "moa-shell")

	// It must survive a restart, or the guardrail forgets by morning.
	again := OpenState(dir)
	if got := again.CanvasFor("okanote"); got != "okanote-design" {
		t.Fatalf("after reopening = %q", got)
	}
	if got := again.Project("moa-shell"); got != "moa" {
		t.Errorf("reverse lookup = %q, want moa", got)
	}

	// A canvas deleted by hand must not refuse the project a new one forever.
	again.Forget("okanote-design")
	if got := OpenState(dir).CanvasFor("okanote"); got != "" {
		t.Errorf("after Forget = %q, want none", got)
	}
	if got := OpenState(dir).CanvasFor("moa"); got != "moa-shell" {
		t.Errorf("Forget took the wrong one: moa = %q", got)
	}
}

func TestStateSurvivesADamagedFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "canvas.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := OpenState(dir)
	if s.CanvasFor("x") != "" {
		t.Error("a damaged file must read as empty, not as anything")
	}
	s.Remember("x", "y") // and it must still be writable afterwards
	if got := OpenState(dir).CanvasFor("x"); got != "y" {
		t.Errorf("after rewriting = %q", got)
	}
}

func TestStateIgnoresBlanks(t *testing.T) {
	s := OpenState(t.TempDir())
	s.Remember("", "a")
	s.Remember("b", "")
	if len(s.Projects) != 0 {
		t.Errorf("blanks were stored: %+v", s.Projects)
	}
	var nilState *State
	nilState.Remember("a", "b") // must not panic
	if nilState.CanvasFor("a") != "" || nilState.Project("b") != "" {
		t.Error("a nil state answered something")
	}
}
