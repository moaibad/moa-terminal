package providers

import (
	"encoding/json"
	"strings"
	"unicode"
)

// Limits keep chat payloads small: the full output is always in the terminal.
const (
	MaxToolInput  = 2000
	MaxToolOutput = 4000
)

// Truncate cuts s to max runes, marking the cut.
func Truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "\n… (truncated)"
}

// PrettyJSON renders tool input compactly for display.
func PrettyJSON(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return string(raw)
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return string(raw)
	}
	return string(b)
}

// FirstLine returns the first non-empty line, shortened.
func FirstLine(s string, max int) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			r := []rune(l)
			if len(r) > max {
				return string(r[:max-1]) + "…"
			}
			return l
		}
	}
	return ""
}

// MaxTitle bounds a conversation title typed into an agent or stored by moa.
const MaxTitle = 200

// CleanTitle makes a title safe to type into a TUI or store as one line:
// control characters (newlines, ESC, ...) become spaces, runs of spaces
// collapse, and the result is cut to MaxTitle runes.
func CleanTitle(s string) string {
	s = strings.Join(strings.Fields(CleanTypedText(s)), " ")
	if r := []rune(s); len(r) > MaxTitle {
		s = strings.TrimSpace(string(r[:MaxTitle]))
	}
	return s
}

// CleanTypedText turns text that will be typed into a terminal into a single
// line: newlines and other control characters (ESC would start a key
// sequence, CR would submit early) become spaces.
func CleanTypedText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == ' ' || r == ' ' {
			return ' '
		}
		return r
	}, s)
}
