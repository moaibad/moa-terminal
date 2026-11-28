package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// hookEvents are the claude hooks moa listens to. SessionStart tells us the
// transcript path (also after /clear), Notification means "waiting for you",
// UserPromptSubmit/Stop bracket a turn. Pre/PostToolUse on AskUserQuestion
// carry the pending question: claude writes the tool call to its transcript
// only after it is answered, so the hook is the only early source.
var hookEvents = []struct{ event, matcher string }{
	{"SessionStart", ""},
	{"Notification", ""},
	{"UserPromptSubmit", ""},
	{"Stop", ""},
	{"PreToolUse", "AskUserQuestion"},
	{"PostToolUse", "AskUserQuestion"},
}

// writeSettings merges the user's central claude settings (optional) with the
// hooks and statusLine moa needs, and writes it to the session's state dir.
// Passed via --settings, so the user's own ~/.claude/settings.json is never
// modified.
func writeSettings(baseFile, stateDir, daemonExe string) (string, error) {
	base := map[string]any{}
	if b, err := os.ReadFile(baseFile); err == nil {
		_ = json.Unmarshal(b, &base)
	}
	cmd := commandPath(daemonExe)
	base["statusLine"] = map[string]any{"type": "command", "command": cmd + " statusline", "padding": 0}

	hooks, _ := base["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	for _, ev := range hookEvents {
		list, _ := hooks[ev.event].([]any)
		entry := map[string]any{
			"hooks": []any{map[string]any{"type": "command", "command": cmd + " hook", "timeout": 10}},
		}
		if ev.matcher != "" {
			entry["matcher"] = ev.matcher
		}
		hooks[ev.event] = append(list, entry)
	}
	base["hooks"] = hooks

	b, err := json.MarshalIndent(base, "", "  ")
	if err != nil {
		return "", err
	}
	out := filepath.Join(stateDir, "claude-settings.json")
	if err := os.WriteFile(out, b, 0o644); err != nil {
		return "", err
	}
	return out, nil
}

// commandPath renders an exe path usable from whatever shell claude runs
// hooks with (Git Bash eats backslashes, so use forward slashes).
func commandPath(exe string) string {
	s := filepath.ToSlash(exe)
	if strings.ContainsAny(s, " ") {
		return `"` + s + `"`
	}
	return s
}
