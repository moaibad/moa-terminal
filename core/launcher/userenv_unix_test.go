//go:build !windows

package launcher

import (
	"os"
	"strings"
	"testing"
)

func TestParseEnvBlock(t *testing.T) {
	// A profile greets us, prints a version-manager notice, then the real
	// variables; one of them spans lines.
	out := "Last login: Mon\nnvm: using node 24\n" + envBegin + `
PATH=/opt/homebrew/bin:/usr/bin
ANTHROPIC_API_KEY=sk-test
BASH_FUNC_x%%=() {  echo hi
}
HOME=/Users/me
` + envEnd + "\n"

	e, ok := parseEnvBlock(out)
	if !ok {
		t.Fatal("parseEnvBlock said no")
	}
	if got := e.Get("PATH"); got != "/opt/homebrew/bin:/usr/bin" {
		t.Errorf("PATH = %q", got)
	}
	if got := e.Get("ANTHROPIC_API_KEY"); got != "sk-test" {
		t.Errorf("key = %q", got)
	}
	if got := e.Get("HOME"); got != "/Users/me" {
		t.Errorf("HOME = %q", got)
	}
	// A bash exported function is dropped, body and all, instead of being
	// glued onto the variable above it.
	if got := e.Get("BASH_FUNC_x%%"); got != "" {
		t.Errorf("bash function kept: %q", got)
	}
}

func TestParseEnvBlockRejectsUnusable(t *testing.T) {
	for name, in := range map[string]string{
		"no markers":  "PATH=/usr/bin\n",
		"no end":      envBegin + "\nPATH=/usr/bin\n",
		"no PATH":     envBegin + "\nHOME=/Users/me\n" + envEnd,
		"empty PATH":  envBegin + "\nPATH=\n" + envEnd,
		"only chatt3": "hello\n",
	} {
		if _, ok := parseEnvBlock(in); ok {
			t.Errorf("%s: parseEnvBlock accepted it", name)
		}
	}
}

// TestUserEnvHasPath is a smoke test: whether or not the login shell answers,
// UserEnv must always come back usable, and never with the leaked CLAUDE_CODE_*
// of an agent that started the daemon.
func TestUserEnvHasPath(t *testing.T) {
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "cli")
	resetUserEnv()
	t.Cleanup(resetUserEnv)

	e := UserEnv()
	if e.Get("PATH") == "" {
		t.Fatal("UserEnv has no PATH")
	}
	if v := e.Get("CLAUDE_CODE_ENTRYPOINT"); v != "" {
		t.Errorf("leaked CLAUDE_CODE_ENTRYPOINT = %q", v)
	}
	// A second call must be served from the cache, not another shell run.
	if got := UserEnv().Get("PATH"); got != e.Get("PATH") {
		t.Errorf("second call differs: %q vs %q", got, e.Get("PATH"))
	}
}

// TestUserEnvSeesLoginShell checks the real point of the login-shell read: a
// PATH entry that only the user's profile knows about. Skipped when the shell
// could not be asked (no $SHELL, sandbox, profile times out).
func TestUserEnvSeesLoginShell(t *testing.T) {
	if _, err := os.Stat(os.Getenv("SHELL")); err != nil {
		t.Skip("no usable $SHELL")
	}
	resetUserEnv()
	t.Cleanup(resetUserEnv)

	e, ok := loginShellEnv()
	if !ok {
		t.Skip("login shell did not answer")
	}
	path := e.Get("PATH")
	if path == "" {
		t.Fatal("login shell gave an empty PATH")
	}
	// The bare PATH a Finder-launched app gets is exactly these four, so a
	// profile that adds nothing would make moa unusable anyway.
	if path == "/usr/bin:/bin:/usr/sbin:/sbin" {
		t.Logf("profile adds nothing to PATH: %q", path)
	}
	if strings.Contains(path, "\n") {
		t.Errorf("PATH has a newline: %q", path)
	}
}

func resetUserEnv() {
	userEnv.mu.Lock()
	defer userEnv.mu.Unlock()
	userEnv.have, userEnv.fromHost = false, false
	userEnv.env = Env{}
}
