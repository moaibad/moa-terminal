package claude

import (
	"strings"
	"unicode/utf8"
)

// boxMaxLines bounds how tall the input box may be (text typed into it in
// the terminal can span lines).
const boxMaxLines = 10

// InputBoxShown reports whether the screen's last lines (non-blank, as the
// daemon's emulator draws them) show claude's input box: a "❯" line right
// under a full-width rule, closed by another rule below. claude keeps the
// box while it works, so a busy tab still counts; its panels (/usage,
// /status, /config…), menus and dialogs replace it.
func (p *Provider) InputBoxShown(lines []string) bool {
	for i := 0; i+1 < len(lines); i++ {
		if !isRule(lines[i]) || !isPromptLine(lines[i+1]) {
			continue
		}
		for j := i + 2; j < len(lines) && j <= i+1+boxMaxLines; j++ {
			if isRule(lines[j]) {
				return true
			}
		}
	}
	return false
}

// isRule: a line of "─" only, wide enough not to be a short underline.
func isRule(l string) bool {
	l = strings.TrimSpace(l)
	if utf8.RuneCountInString(l) < 20 {
		return false
	}
	for _, r := range l {
		if r != '─' {
			return false
		}
	}
	return true
}

// isPromptLine: the box's first line, "❯" (or "!" in bash mode).
func isPromptLine(l string) bool {
	l = strings.TrimLeft(l, " ")
	return strings.HasPrefix(l, "❯") || strings.HasPrefix(l, "!")
}
