package claude

import (
	"strings"
	"unicode/utf8"
)

const (
	// boxMaxLines bounds how tall the input box may be: text typed into it
	// wraps (claude folds a long paste into "[Pasted text #1]").
	boxMaxLines = 40
	// footerMaxLines bounds what claude draws under the box (model, mode,
	// context and notification lines): the box sits at the bottom, so an
	// old frame higher up can't count.
	footerMaxLines = 8
)

// InputBoxShown reports whether the screen's last lines (non-blank, as the
// daemon's emulator draws them) show claude's input box: a "❯" line right
// under a full-width rule, closed by another rule near the bottom. claude
// keeps the box while it works, so a busy tab still counts; its panels
// (/usage, /status, /config…), menus and dialogs replace it.
func (p *Provider) InputBoxShown(lines []string) bool {
	return inputBoxShown(lines)
}

// TurnEndedOnScreen: claude shows "esc to interrupt" (in its footer or the
// spinner line) for as long as a turn runs; with the input box back and
// that hint gone, the turn is over.
func (p *Provider) TurnEndedOnScreen(lines []string) bool {
	if !inputBoxShown(lines) {
		return false
	}
	for _, l := range lines {
		if strings.Contains(strings.ToLower(l), "esc to interrupt") {
			return false
		}
	}
	return true
}

func inputBoxShown(lines []string) bool {
	for j := len(lines) - 1; j >= 0 && j >= len(lines)-footerMaxLines; j-- {
		if !isRule(lines[j]) {
			continue
		}
		// The box's top is the nearest rule above its bottom one.
		for i := j - 1; i >= 0 && i >= j-1-boxMaxLines; i-- {
			if isRule(lines[i]) {
				return i+1 < j && isPromptLine(lines[i+1])
			}
		}
		return false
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
