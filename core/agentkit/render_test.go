package agentkit

import (
	"strings"
	"testing"
)

func TestInstructionsEmptyKit(t *testing.T) {
	if got := New().Instructions("/opt/moa_daemon"); got != "" {
		t.Fatalf("an empty kit rendered %q", got)
	}
}

func TestInstructionsCarriesEachTool(t *testing.T) {
	k := New(
		Tool{Name: "browser", Summary: "Drive the Browser pane.", Usage: "moa_daemon browser open URL", NeedsWindow: true},
		Tool{Name: "notes", Summary: "Write a note."},
	)
	got := k.Instructions("/opt/moa_daemon")
	for _, want := range []string{
		"## browser", "Drive the Browser pane.", "moa_daemon browser open URL",
		windowNote, "## notes", "Write a note.",
		"/opt/moa_daemon", "$MOA_SESSION_ID",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("instructions miss %q:\n%s", want, got)
		}
	}
	// Only the tool that needs the window says so.
	if n := strings.Count(got, windowNote); n != 1 {
		t.Errorf("window note appears %d times, want 1", n)
	}
}

func TestInstructionsWithoutExePath(t *testing.T) {
	got := New(Tool{Name: "browser"}).Instructions("")
	if strings.Contains(got, "when it is not on your PATH") {
		t.Errorf("no exe path, yet the text points at one:\n%s", got)
	}
	if !strings.Contains(got, "moa_daemon") {
		t.Errorf("the program is never named:\n%s", got)
	}
}

func TestHelpAddsTheWindowNoteOnce(t *testing.T) {
	if h := (Tool{Usage: "x"}).Help(); h != "x" {
		t.Errorf("a tool that works without the window got %q", h)
	}
	h := Tool{Usage: "x", NeedsWindow: true}.Help()
	if !strings.HasPrefix(h, "x\n\n") || !strings.HasSuffix(h, windowNote) {
		t.Errorf("Help() = %q", h)
	}
	if h := (Tool{NeedsWindow: true}).Help(); h != windowNote {
		t.Errorf("a tool with no usage got %q", h)
	}
}

func TestInstructionsCarriesNotes(t *testing.T) {
	got := New(Tool{Name: "browser"}).WithNotes(Note{Title: "What the user attaches", Body: "Paths, one per line.\n"}).Instructions("")
	note, tool := strings.Index(got, "## What the user attaches"), strings.Index(got, "## browser")
	if note < 0 || !strings.Contains(got, "Paths, one per line.") {
		t.Fatalf("note missing:\n%s", got)
	}
	if tool < note {
		t.Errorf("notes should come before the tools:\n%s", got)
	}
}
