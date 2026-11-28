package providers

import (
	"encoding/json"
	"strings"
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
	return string(r[:max]) + "\n… (dipotong)"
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
