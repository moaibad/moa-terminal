package providers

import (
	"errors"
	"regexp"
	"strings"
)

// Reasons TypingBlocked refuses to type into a tab. They are shown to the
// user, so they say what to do.
var (
	ErrAgentBusy    = errors.New("the agent is busy; try again when it is idle")
	ErrDialogOpen   = errors.New("the agent shows a menu or dialog; answer it in the terminal first")
	ErrStateUnknown = errors.New("can't tell whether the agent is idle")
)

// dialogMarkers recognise a TUI waiting for a choice. Ported from the UI's
// prompt detection (ui/src/modules/prompts/detect.ts) so the daemon refuses
// the same screens the chat bar waits on. A bare "❯" is claude's normal input
// prompt, so only a numbered option after it counts. "Esc to cancel" is left
// out: this reads raw output, where agy's busy footer ("esc to cancel") from
// a turn that just ended would block an idle tab; real dialogs carry one of
// the other markers.
var dialogMarkers = []*regexp.Regexp{
	regexp.MustCompile(`↑\s*/\s*↓`),
	// Any "Enter to <verb>" hint: claude's /model menu says "Enter to save",
	// which a confirm/select/continue list missed (text got typed into it).
	regexp.MustCompile(`(?i)\benter\s+to\s+[a-z]+`),
	// "Return to" only with a TUI's verbs: "return to the previous step" is
	// plain English in an agent's answer.
	regexp.MustCompile(`(?i)\breturn\s+to\s+(confirm|select|continue|save|submit|send|accept|apply)\b`),
	regexp.MustCompile(`(?i)\benter\s+confirm`),
	// Panels: claude's /usage, /status, /help ("←/→ to switch · Esc to
	// close"), /config ("↓ to navigate · ↑ to switch tabs · Esc to go
	// back"). A bare "esc to cancel" stays out (agy's busy footer).
	regexp.MustCompile(`(?i)\besc\s+to\s+(close|go\s+back)\b`),
	regexp.MustCompile(`←\s*/\s*→\s+to\s+[a-zA-Z]+`),
	regexp.MustCompile(`[↑↓]\s+to\s+(navigate|switch)\b`),
	regexp.MustCompile(`(?i)\(y/n\)|\[y/n\]`),
	regexp.MustCompile(`(?i)do you (trust|want to proceed|want to make this edit)`),
	regexp.MustCompile(`(?i)trust this folder`),
	regexp.MustCompile(`(?m)^\s*[❯›>▶]\s*1\.\s+\S`),
}

// dialogLines is how many of the last drawn lines decide: menus and their key
// hints render at the bottom, while older conversation text (which may
// mention "(y/n)") sits above.
const dialogLines = 24

// DialogShown reports whether the end of raw terminal output shows a menu or
// dialog.
func DialogShown(raw []byte) bool {
	lines := LastLines(StripANSI(raw), dialogLines)
	text := strings.Join(lines, "\n")
	for _, r := range dialogMarkers {
		if r.MatchString(text) {
			return true
		}
	}
	return false
}

// screenDialogLines is how many of the drawn screen's last lines decide:
// menus and their key hints render at the bottom, while the conversation
// above may quote any of the markers. Same as the chat bar's check.
const screenDialogLines = 6

// completionMarkers recognise an input's completion popup, which typing a
// slash command opens (agy: "/clear  Clear conversation…" over
// "↑/↓ Navigate · enter Select · tab Complete"). Its markers look like a
// menu's, but Enter there runs the completion of what was typed.
var completionMarkers = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\btab\s+complete\b`),
}

// CompletionOnScreen reports whether the bottom of a drawn screen shows an
// input's completion popup.
func CompletionOnScreen(lines []string) bool {
	if len(lines) > screenDialogLines {
		lines = lines[len(lines)-screenDialogLines:]
	}
	text := strings.Join(lines, "\n")
	for _, r := range completionMarkers {
		if r.MatchString(text) {
			return true
		}
	}
	return false
}

// DialogOnScreen reports whether the bottom of a drawn screen (the last
// non-blank lines, as Session.Screen gives them) shows a menu or dialog.
func DialogOnScreen(lines []string) bool {
	if len(lines) > screenDialogLines {
		lines = lines[len(lines)-screenDialogLines:]
	}
	text := strings.Join(lines, "\n")
	for _, r := range dialogMarkers {
		if r.MatchString(text) {
			return true
		}
	}
	return false
}

// LastLines returns up to n last non-blank lines, trimmed.
func LastLines(s string, n int) []string {
	all := strings.Split(s, "\n")
	var out []string
	for i := len(all) - 1; i >= 0 && len(out) < n; i-- {
		if l := strings.TrimSpace(all[i]); l != "" {
			out = append(out, l)
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// StripANSI turns raw TUI output into rough text lines. Cursor moves that
// jump to another row become line breaks, so text a TUI paints in separate
// places does not run together; other escape sequences are dropped.
func StripANSI(raw []byte) string {
	var b strings.Builder
	s := string(raw)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == 0x1b && i+1 < len(s):
			i = skipEscape(s, i, &b)
		case c == '\r':
			if i+1 >= len(s) || s[i+1] != '\n' {
				b.WriteByte('\n')
			}
		case c == '\n' || c == '\t':
			b.WriteByte(c)
		case c < 0x20 || c == 0x7f:
			// other control characters carry no text
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// skipEscape consumes the escape sequence starting at s[i] (ESC) and returns
// the index of its last byte.
func skipEscape(s string, i int, b *strings.Builder) int {
	switch s[i+1] {
	case '[': // CSI: parameters then one final byte 0x40..0x7e
		j := i + 2
		for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
			j++
		}
		if j < len(s) && strings.IndexByte("HfABEFd", s[j]) >= 0 {
			b.WriteByte('\n')
		}
		return min(j, len(s)-1)
	case ']', 'P', 'X', '^', '_': // string sequences end with BEL or ESC \
		for j := i + 2; j < len(s); j++ {
			if s[j] == 0x07 {
				return j
			}
			if s[j] == 0x1b && j+1 < len(s) && s[j+1] == '\\' {
				return j + 1
			}
		}
		return len(s) - 1
	case '(', ')', '*', '+': // charset designation: ESC ( B
		return min(i+2, len(s)-1)
	}
	return i + 1 // two-byte sequence (ESC 7, ESC =, ...)
}
