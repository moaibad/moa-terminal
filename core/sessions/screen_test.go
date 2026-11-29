package sessions

import (
	"strings"
	"testing"
	"time"
)

// The screen shows what is drawn now, not what was printed last: a status
// line overwritten in place is gone from it.
func TestScreenShowsTheCurrentDrawing(t *testing.T) {
	s := newScreen(40, 6)
	defer s.close()
	s.write([]byte("hello\r\nesc to cancel"))
	s.write([]byte("\r\x1b[2K? for shortcuts")) // the footer redrawn in place
	got, ok := s.lines(6)
	if !ok || strings.Join(got, "|") != "hello|? for shortcuts" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

// A highlighted list row has only its background to tell it apart.
func TestScreenReadsRowBackgrounds(t *testing.T) {
	s := newScreen(40, 6)
	defer s.close()
	s.write([]byte("  first\r\n\x1b[48;2;138;173;244m  second  \x1b[0m\r\n  third"))
	lines, bgs, ok := s.linesWithBg(6, 1)
	if !ok || len(lines) != 3 || len(bgs) != 3 {
		t.Fatalf("lines %q bgs %q ok=%v", lines, bgs, ok)
	}
	if bgs[0] != "" || bgs[1] != "#8aadf4" || bgs[2] != "" {
		t.Fatalf("bgs %q", bgs)
	}
}

// A query the agent sends (cursor position) gets an answer from the
// emulator; nobody reads it, so Write must not block on it.
func TestScreenDoesNotBlockOnQueries(t *testing.T) {
	s := newScreen(40, 6)
	defer s.close()
	done := make(chan struct{})
	go func() {
		for i := 0; i < 50; i++ {
			s.write([]byte("\x1b[6n\x1b[c"))
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("write blocked on a terminal query")
	}
}

func TestScreenResize(t *testing.T) {
	s := newScreen(10, 3)
	defer s.close()
	s.resize(80, 24)
	s.write([]byte(strings.Repeat("x", 60)))
	got, _ := s.lines(1)
	if len(got) != 1 || len(got[0]) != 60 {
		t.Fatalf("got %q", got)
	}
}
