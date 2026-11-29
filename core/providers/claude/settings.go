package claude

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// hookEvents are the claude hooks moa listens to. SessionStart tells us the
// transcript path (also after /clear), Notification means "waiting for you",
// UserPromptSubmit/Stop bracket a turn. Pre/PostToolUse on AskUserQuestion
// carry the pending question: claude writes the tool call to its transcript
// only after it is answered, so the hook is the only early source.
// PostToolUseFailure ends a question that was rejected or interrupted.
var hookEvents = []struct{ event, matcher string }{
	{"SessionStart", ""},
	{"Notification", ""},
	{"UserPromptSubmit", ""},
	{"Stop", ""},
	{"PreToolUse", "AskUserQuestion"},
	{"PostToolUse", "AskUserQuestion"},
	{"PostToolUseFailure", "AskUserQuestion"},
}

// writeSettings merges the user's central claude settings (optional) with the
// hooks and statusLine moa needs, and writes it to the session's state dir.
// Passed via --settings, so the user's own ~/.claude/settings.json is never
// modified.
func writeSettings(baseFile, stateDir, daemonExe string, readDirs []string) (string, error) {
	// A settings file that can't be read must stop the session: running
	// without it would silently drop the user's rules (deny lists, hooks).
	base := map[string]any{}
	b, err := os.ReadFile(baseFile)
	switch {
	case err == nil:
		if len(bytes.TrimSpace(b)) > 0 {
			if err := json.Unmarshal(b, &base); err != nil {
				return "", fmt.Errorf("%s is not valid JSON: %w", baseFile, err)
			}
			if base == nil { // the file says "null"
				base = map[string]any{}
			}
		}
	case !errors.Is(err, fs.ErrNotExist):
		return "", fmt.Errorf("read %s: %w", baseFile, err)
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
	allowReads(base, readDirs)

	b, err = json.MarshalIndent(base, "", "  ")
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

// allowReads lets claude read files under dirs (moa's attachments) without
// asking, by adding permissions.allow rules to the session's settings. The
// user's own rules stay, and deny rules still win over these.
func allowReads(base map[string]any, dirs []string) {
	var rules []any
	for _, d := range dirs {
		if st, err := os.Stat(d); err != nil || !st.IsDir() {
			continue
		}
		rules = append(rules, "Read("+posixRulePath(d)+"/**)")
	}
	if len(rules) == 0 {
		return
	}
	perms, _ := base["permissions"].(map[string]any)
	if perms == nil {
		perms = map[string]any{}
	}
	allow, _ := perms["allow"].([]any)
	perms["allow"] = append(allow, rules...)
	base["permissions"] = perms
}

// posixRulePath writes an absolute path the way claude's permission rules
// match it. On Windows that means the drive as a lower case POSIX folder,
// anchored with "//" (C:\Users\x becomes //c/Users/x). A Unix path is
// already an absolute POSIX path, so it is used as it is — "//Users/x" would
// be a different, doubled root.
func posixRulePath(p string) string {
	p = filepath.ToSlash(filepath.Clean(p))
	if runtime.GOOS != "windows" {
		return p
	}
	if len(p) >= 2 && p[1] == ':' {
		p = "/" + strings.ToLower(p[:1]) + p[2:]
	}
	return "/" + p
}
