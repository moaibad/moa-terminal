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
