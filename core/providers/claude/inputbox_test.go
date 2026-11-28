package claude

import (
	"strings"
	"testing"

	"moa/core/providers"
)

var rule = strings.Repeat("─", 95)

// Screens as the daemon read them from claude 2.1.332.
func TestInputBoxShown(t *testing.T) {
	p := New(providers.Deps{})
	cases := []struct {
		name  string
		lines []string
		want  bool
	}{
		{"idle", []string{"  ⎿  Export cancelled", rule, "❯ ", rule, "  Opus 5.5 · context 7% · 5h 61%", "  ⏵⏵ auto mode on (shift+tab to cycle)"}, true},
		{"busy", []string{"✻ Thinking… (12s · esc to interrupt)", rule, "❯ ", rule, "  Opus 5.5 · context 9%", "  ⏵⏵ auto mode on (shift+tab to cycle) · esc to interrupt"}, true},
		{"text typed in the terminal", []string{rule, "❯ first line", "  second line", rule, "  Opus 5.5"}, true},
		{"bash mode", []string{rule, "! ls", rule, "  ! for bash mode"}, true},
		// The user's /usage panel: its footer was on screen, but a taller one
		// pushes it off, so only the missing box tells.
		{"/usage", []string{"  Usage by model:", "  claude-opus-5-5:        1.0k input, 1.7k output", "  ←/→ to switch · f to fix 1 of 4 · d to show day · w to show week · Esc to close"}, false},
		{"/usage, footer off screen", []string{"  12%  See what fills your context · run /context", "  Skills                  % of usage", "  /seo                            2%", "  Subagents               % of usage          ↓"}, false},
		{"/permissions", []string{"  ╭" + rule + "╮", "  │ ⌕ Search…  │", "  ╰" + rule + "╯", "  ❯ Add a new rule…", "  ↓ to navigate · ←/→ to switch · / to search · Esc to close"}, false},
		{"/model", []string{"  ❯ 1.  Default (recommended) ✔  Opus 5.5", "    2.  Opus 5.5", "  s to use this session only · Enter to save · Esc to cancel"}, false},
		{"starting", []string{" ▐▛███▛█   Claude Code v2.1.332", "▝▜██████▀  Opus 5.5 with high effort · Claude Max"}, false},
		{"rule without a box", []string{rule, "  some output", rule}, false},
	}
	for _, c := range cases {
		if got := p.InputBoxShown(c.lines); got != c.want {
			t.Errorf("%s: InputBoxShown = %v, want %v", c.name, got, c.want)
		}
	}
}
