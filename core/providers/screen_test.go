package providers

import (
	"errors"
	"strings"
	"testing"
)

func TestDialogShown(t *testing.T) {
	trust := "\x1b[?25l\x1b[2J\x1b[1;1HDo you trust the files in this folder?\x1b[3;3H\x1b[36m> Yes, I trust this folder\x1b[0m\x1b[4;3H  No, exit\x1b[6;1H\x1b[2m↑/↓ Navigate · enter Confirm\x1b[0m"
	if !DialogShown([]byte(trust)) {
		t.Fatal("agy trust dialog not recognised")
	}
	menu := "│ Do you want to proceed?   │\r\n│ ❯ 1. Yes                  │\r\n│   2. No                   │\r\n"
	if !DialogShown([]byte(menu)) {
		t.Fatal("numbered menu not recognised")
	}
	idle := "\x1b[1;1H────────\r\n\x1b[2;1H❯ \x1b[3;1H────────\r\n  Opus 5.5 · context 5%\r\n"
	if DialogShown([]byte(idle)) {
		t.Fatal("claude's idle prompt taken for a dialog")
	}
	// Old conversation text far above the bottom lines doesn't count.
	old := "agent said: reply (y/n)\n" + strings.Repeat("more output\n", 40) + "❯ "
	if DialogShown([]byte(old)) {
		t.Fatal("marker far above the bottom counted")
	}
}

func TestStripANSI(t *testing.T) {
	got := StripANSI([]byte("\x1b]0;title\x07a\x1b[31mb\x1b[0m\x1b(Bc\x1b[5;1Hd\r\ne"))
	if got != "abc\nd\ne" {
		t.Fatalf("%q", got)
	}
}

func TestTypingBlocked(t *testing.T) {
	o := &OpenSession{Write: func([]byte) error { return nil }, Busy: func() bool { return false }, Tail: func() []byte { return []byte("❯ ") }}
	if err := o.TypingBlocked(); err != nil {
		t.Fatal(err)
	}
	o.Busy = func() bool { return true }
	if !errors.Is(o.TypingBlocked(), ErrAgentBusy) {
		t.Fatal("busy not refused")
	}
	o.Busy = func() bool { return false }
	o.Tail = func() []byte { return []byte("Enter to confirm · Esc to cancel") }
	if !errors.Is(o.TypingBlocked(), ErrDialogOpen) {
		t.Fatal("dialog not refused")
	}
	if !errors.Is((&OpenSession{Write: o.Write}).TypingBlocked(), ErrStateUnknown) {
		t.Fatal("unknown state not refused")
	}
}

func TestCleanTitle(t *testing.T) {
	if got := CleanTitle("  Login\r\nfix\x1b[2J\tnow "); got != "Login fix [2J now" {
		t.Fatalf("%q", got)
	}
	if got := CleanTitle(strings.Repeat("é", 300)); len([]rune(got)) != MaxTitle {
		t.Fatalf("not cut: %d", len([]rune(got)))
	}
	if got := Truncate("abcdef", 3); got != "abc\n… (truncated)" {
		t.Fatalf("%q", got)
	}
}

func TestAgyBusyFooterIsNotADialog(t *testing.T) {
	raw := []byte("> \r\nesc to cancel auto · Gemini 3.8 Flash · low\r\n⣷ Generating...\r\n> \r\n? for shortcuts\r\n")
	if DialogShown(raw) {
		t.Fatal("agy's busy footer was read as a dialog")
	}
	trust := []byte("Do you trust the contents of this project?\r\n> Yes, I trust this folder\r\n No, exit\r\n ↑/↓ Navigate · enter Confirm\r\n")
	if !DialogShown(trust) {
		t.Fatal("agy's trust dialog was missed")
	}
}

func TestDialogOnScreen(t *testing.T) {
	idle := []string{"> buat md file", "● Edited 1 file (test.md)", ">", "? for shortcuts        auto · Gemini 4 Hydrogen · high"}
	if DialogOnScreen(idle) {
		t.Fatal("idle agy read as a dialog")
	}
	trust := []string{"Do you trust the contents of this project?", "> Yes, I trust this folder", "  No, exit", "↑/↓ Navigate · enter Confirm"}
	if !DialogOnScreen(trust) {
		t.Fatal("agy trust dialog missed")
	}
	// A marker quoted far above the bottom lines is conversation, not a menu.
	quoted := []string{"The menu says (y/n) here", "a", "b", "c", "d", "e", "f", "> "}
	if DialogOnScreen(quoted) {
		t.Fatal("old text above the bottom lines read as a dialog")
	}
}

func TestTypingBlockedPrefersTheScreen(t *testing.T) {
	o := &OpenSession{Write: func([]byte) error { return nil }, Busy: func() bool { return false },
		// The raw tail still holds an answered dialog...
		Tail: func() []byte { return []byte("Enter to confirm · Esc to cancel") },
		// ...but the screen shows the idle prompt now.
		Screen: func() ([]string, bool) { return []string{"> ", "? for shortcuts"}, true }}
	if err := o.TypingBlocked(); err != nil {
		t.Fatalf("blocked by stale output: %v", err)
	}
	o.Screen = func() ([]string, bool) {
		return []string{"❯ 1. Yes", "  2. No", "Enter to confirm · Esc to cancel"}, true
	}
	if !errors.Is(o.TypingBlocked(), ErrDialogOpen) {
		t.Fatal("dialog on screen not refused")
	}
	o.Screen = func() ([]string, bool) { return nil, false } // unreadable: falls back to the tail
	if !errors.Is(o.TypingBlocked(), ErrDialogOpen) {
		t.Fatal("fallback to the tail lost")
	}
}

// claude 2.1.332's /model menu, as the daemon's screen read it.
func TestClaudeModelMenuIsADialog(t *testing.T) {
	menu := []string{
		"    3.  Fable 5.2                For your toughest challenges",
		"    4.  Sonnet 5.5               Most efficient for simpler tasks",
		"    5.  Haiku 5.5                Fastest for quick answers",
		"    ▸   More models",
		"  ● High effort ←/→ to adjust",
		"  s to use this session only · Enter to save · Esc to cancel",
	}
	if !DialogOnScreen(menu) {
		t.Fatal("claude's /model menu not seen as a menu")
	}
	idle := []string{"❯ Try \"write a test for <filepath>\"", "  Opus 5.5 · 5h 48%", "  ⏵⏵ auto mode on (shift+tab to cycle)"}
	if DialogOnScreen(idle) {
		t.Fatal("claude's idle prompt read as a menu")
	}
}

// Footers of claude 2.1.332's panels, as the daemon's screen read them.
func TestClaudePanelsAreDialogs(t *testing.T) {
	for _, footer := range []string{
		"  ←/→ to switch · f to fix 1 of 4 · d to show day · w to show week · Esc to close", // /usage
		"  ←/→ to switch · Esc to close",                                                    // /status, /help
		"  ↓ to navigate · ↑ to switch tabs · Esc to go back",                               // /config
		"  ↓ to navigate · ←/→ to switch · / to search · Esc to close",                      // /permissions
		"  Ctrl+A to show all projects · Ctrl+B to only show current branch · Esc to close", // /resume
		"  ←/→ to adjust · s to use this session only · Enter to save · Esc to cancel",      // /effort
	} {
		if !DialogOnScreen([]string{"  some panel text", footer}) {
			t.Errorf("not seen as a panel: %q", footer)
		}
	}
	idle := []string{"❯ ", "  Opus 5.5 · context 7% · 5h 61%", "  ⏵⏵ auto mode on (shift+tab to cycle) · ← for agents"}
	if DialogOnScreen(idle) {
		t.Error("claude's idle footer read as a panel")
	}
	busyAgy := []string{">", "esc to cancel                    auto · Gemini 4 Hydrogen · high"}
	if DialogOnScreen(busyAgy) {
		t.Error("agy's busy footer read as a panel")
	}
}

func TestReturnToInProseIsNotADialog(t *testing.T) {
	if DialogOnScreen([]string{"You can return to the previous step later."}) {
		t.Error("plain 'return to' read as a dialog")
	}
	if !DialogOnScreen([]string{"Press return to continue"}) {
		t.Error("'return to continue' not seen")
	}
}

// agy's slash completion, as typing "/clear" draws it: a menu by its
// markers, but a completion popup, which Enter after the typed command runs.
func TestAgyCompletionPopup(t *testing.T) {
	popup := []string{"> /clear", "─────────", "> /clear  Clear conversation and start a new one", "  ↑/↓ Navigate · enter Select · tab Complete", "esc to cancel    accept-edits · Gemini 4 Hydrogen · high"}
	if !DialogOnScreen(popup) || !CompletionOnScreen(popup) {
		t.Fatal("completion popup not recognised")
	}
	trust := []string{"Do you trust the contents of this project?", "> Yes, I trust this folder", "  No, exit", "↑/↓ Navigate · enter Confirm"}
	if CompletionOnScreen(trust) {
		t.Fatal("folder trust read as a completion popup")
	}
}
