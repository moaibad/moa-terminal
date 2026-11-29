package sessions

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/charmbracelet/x/vt"
)

// screen is the session's terminal as it is drawn, kept in the daemon: a
// headless emulator fed with everything the agent prints. Raw output alone
// misleads: a status line from a turn that just ended ("esc to cancel")
// reads like a dialog, and a dialog that was answered still sits in the
// last bytes. Checks that must not type into a dialog read this instead.
type screen struct {
	mu   sync.Mutex
	emu  *vt.Emulator
	dead bool // the emulator panicked once: stop feeding it
}

func newScreen(cols, rows int) *screen {
	e := vt.NewEmulator(cols, rows)
	// The emulator answers terminal queries (cursor position, device
	// attributes) into an unbuffered pipe, and Write blocks until someone
	// reads it. The window's own terminal already answers the agent, so
	// these replies are only drained and dropped.
	go func() { _, _ = io.Copy(io.Discard, e) }()
	return &screen{emu: e}
}

// write feeds output to the emulator. A parser bug must never take the
// session's output pump down with it, so a panic only retires the screen.
func (s *screen) write(b []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dead {
		return
	}
	defer func() {
		if recover() != nil {
			s.dead = true
		}
	}()
	_, _ = s.emu.Write(b)
}

func (s *screen) resize(cols, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dead || cols <= 0 || rows <= 0 {
		return
	}
	defer func() {
		if recover() != nil {
			s.dead = true
		}
	}()
	s.emu.Resize(cols, rows)
}

// lines returns the last n non-blank lines on screen, right-trimmed; nil
// when the screen can't be read (then callers must not assume it's safe).
func (s *screen) lines(n int) ([]string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dead {
		return nil, false
	}
	all := strings.Split(s.emu.String(), "\n")
	var out []string
	for i := len(all) - 1; i >= 0 && len(out) < n; i-- {
		if l := strings.TrimRight(all[i], " \t\r"); strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, true
}

// linesWithBg is lines(n) plus each line's background colour at column col
// ("#rrggbb", "" for the terminal's default): a TUI's highlighted list row
// is drawn with a background only, no text marks it. Its lines hold one
// rune per terminal column, so a rune index is a column: a wide glyph's
// second cell reads as a space (in String() it is missing, which shifted
// everything after it by one), and a grapheme of several runes keeps only
// its first.
func (s *screen) linesWithBg(n, col int) ([]string, []string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dead {
		return nil, nil, false
	}
	w, h := s.emu.Width(), s.emu.Height()
	all := make([]string, h)
	for y := range h {
		all[y] = cellLine(s.emu, y, w)
	}
	var out, bgs []string
	for y := len(all) - 1; y >= 0 && len(out) < n; y-- {
		if l := strings.TrimRight(all[y], " \t\r"); strings.TrimSpace(l) != "" {
			out = append(out, l)
			bgs = append(bgs, cellBg(s.emu, col, y))
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
		bgs[i], bgs[j] = bgs[j], bgs[i]
	}
	return out, bgs, true
}

func cellLine(e *vt.Emulator, y, w int) string {
	var b strings.Builder
	for x := range w {
		c := e.CellAt(x, y)
		if c == nil || c.Content == "" {
			b.WriteByte(' ')
			continue
		}
		r, _ := utf8.DecodeRuneInString(c.Content)
		b.WriteRune(r)
	}
	return b.String()
}

func cellBg(e *vt.Emulator, x, y int) string {
	c := e.CellAt(x, y)
	if c == nil || c.Style.Bg == nil {
		return ""
	}
	r, g, b, _ := c.Style.Bg.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}

func (s *screen) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.emu.Close()
}

// Screen returns the last n non-blank lines of the session's terminal as
// it is drawn now, and whether the screen could be read.
func (s *Session) Screen(n int) ([]string, bool) {
	if s.scr == nil {
		return nil, false
	}
	return s.scr.lines(n)
}

// ScreenBg is Screen plus each line's background colour at column col.
func (s *Session) ScreenBg(n, col int) ([]string, []string, bool) {
	if s.scr == nil {
		return nil, nil, false
	}
	return s.scr.linesWithBg(n, col)
}
