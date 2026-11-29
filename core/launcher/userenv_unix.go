//go:build !windows

package launcher

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// A desktop session hands a GUI app almost nothing: macOS gives an app
// started from Finder or the Dock only PATH=/usr/bin:/bin:/usr/sbin:/sbin,
// so claude, agy, opencode and node installed under /opt/homebrew/bin,
// ~/.local/bin or nvm would never resolve and every session would fail to
// start. So UserEnv asks the user's login shell for the environment it
// builds — the Unix answer to the token read in userenv_windows.go.

const (
	// userEnvTTL is how long a shell's answer is reused. A refresh happens
	// in the background, so only the very first call waits for a shell.
	userEnvTTL = 30 * time.Second
	// loginEnvTimeout bounds a profile that hangs (a prompt, a network
	// call); the daemon falls back to its own environment instead.
	loginEnvTimeout = 8 * time.Second
)

// Markers bracket the variables so a profile's own chatter — motd, version
// managers, powerlevel10k's instant prompt — can't be read as one.
const (
	envBegin = "__moa_env_begin__"
	envEnd   = "__moa_env_end__"
)

var userEnv struct {
	mu       sync.Mutex
	env      Env
	at       time.Time
	have     bool
	refresh  bool // a background refresh is already running
	fromHost bool // the cached value is the fallback, not a shell's answer
}

// UserEnv returns the environment a fresh login shell would give this user.
// The answer is cached: Resolve, every helper call and the file picker all
// ask for it, and running a login shell costs a few hundred milliseconds.
func UserEnv() Env {
	userEnv.mu.Lock()
	cached, have, stale := userEnv.env, userEnv.have, time.Since(userEnv.at) >= userEnvTTL
	if have && !stale {
		userEnv.mu.Unlock()
		return cached.Clone()
	}
	if have {
		// Serve the cached value and renew it behind the caller's back, so
		// no UI action ever waits on the user's shell profile.
		if !userEnv.refresh {
			userEnv.refresh = true
			go refreshUserEnv()
		}
		userEnv.mu.Unlock()
		return cached.Clone()
	}
	userEnv.mu.Unlock()

	e, ok := loginShellEnv()
	e = pick(e, ok)
	userEnv.mu.Lock()
	userEnv.env, userEnv.at, userEnv.have, userEnv.fromHost = e, time.Now(), true, !ok
	userEnv.mu.Unlock()
	return e.Clone()
}

// refreshUserEnv renews the cache in the background. The flag is cleared
// whatever happens, so one bad run can't stop every later refresh.
func refreshUserEnv() {
	defer func() {
		userEnv.mu.Lock()
		userEnv.refresh = false
		userEnv.mu.Unlock()
	}()

	e, ok := loginShellEnv()
	userEnv.mu.Lock()
	defer userEnv.mu.Unlock()
	// A shell that failed this time leaves the last good answer in place,
	// rather than downgrading the daemon's sessions to the thin fallback.
	if ok || userEnv.fromHost {
		userEnv.env, userEnv.fromHost = pick(e, ok), !ok
	}
	userEnv.at = time.Now()
}

func pick(e Env, ok bool) Env {
	if ok {
		return e
	}
	return hostEnv()
}

// hostEnv is the fallback: the daemon's own environment minus what an agent
// that started moa leaked into it (spike S4: inherited CLAUDE_CODE_* made
// claude stop writing its transcript).
func hostEnv() Env {
	e := NewEnv(os.Environ())
	for _, kv := range os.Environ() {
		k, _, ok := strings.Cut(kv, "=")
		if ok && strings.HasPrefix(k, "CLAUDE") {
			e.Delete(k)
		}
	}
	return e
}

// loginShellEnv runs the user's shell as a login shell and reads its
// environment. Interactive first: PATH is set in ~/.zshrc or ~/.bashrc at
// least as often as in a login profile.
func loginShellEnv() (Env, bool) {
	sh := strings.TrimSpace(os.Getenv("SHELL"))
	if sh == "" || !filepath.IsAbs(sh) {
		sh = defaultShell()
	}
	for _, flags := range [][]string{{"-i", "-l", "-c"}, {"-l", "-c"}} {
		if e, ok := runLoginShell(sh, flags); ok {
			return e, true
		}
	}
	return Env{}, false
}

func defaultShell() string {
	if runtime.GOOS == "darwin" {
		return "/bin/zsh"
	}
	return "/bin/sh"
}

// seedVars are passed through to the shell. Everything else is withheld so
// the profile builds PATH from scratch instead of appending to the daemon's,
// and so an agent that started moa can't leak its variables through it.
var seedVars = []string{
	"HOME", "USER", "LOGNAME",
	"LANG", "LC_ALL", "LC_CTYPE",
	// launchd owns the per-user TMPDIR on macOS; a shell won't recreate it.
	"TMPDIR",
	// Agents push to git and talk to the desktop, so keep the sockets.
	"SSH_AUTH_SOCK", "DISPLAY", "WAYLAND_DISPLAY", "XDG_RUNTIME_DIR",
	"__CF_USER_TEXT_ENCODING",
}

func runLoginShell(sh string, flags []string) (Env, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), loginEnvTimeout)
	defer cancel()

	script := "echo " + envBegin + "; env; echo " + envEnd
	cmd := exec.CommandContext(ctx, sh, append(append([]string{}, flags...), script)...)
	env := []string{
		"SHELL=" + sh,
		// A profile that appends to PATH needs a base; this is what macOS
		// path_helper starts from anyway.
		"PATH=/usr/bin:/bin:/usr/sbin:/sbin",
		// Keep profiles from drawing prompts or paging their output.
		"TERM=dumb",
		"PAGER=cat",
	}
	for _, k := range seedVars {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	cmd.Env = env

	var out bytes.Buffer
	cmd.Stdout = &out
	// Stdin stays nil, so the shell reads /dev/null and a profile that asks
	// a question gives up instead of waiting.
	hideWindow(cmd) // own process group: the timeout kills the profile's children too
	cmd.WaitDelay = time.Second
	cmd.Cancel = func() error { return KillTree(cmd) }
	_ = cmd.Run() // a non-zero exit still prints a usable environment

	return parseEnvBlock(out.String())
}

// envLine matches the start of a variable in `env` output. '%' is in there
// for bash's exported functions (BASH_FUNC_name%%=() { ... }): their body
// lines must be recognised as theirs, or they would be glued onto whatever
// variable came before. posixName then drops the functions themselves.
var envLine = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_%]*=`)

var posixName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// parseEnvBlock reads the variables between the markers. A line that does not
// start a new variable continues the previous value, so multi-line values
// survive intact.
func parseEnvBlock(s string) (Env, bool) {
	i := strings.Index(s, envBegin)
	if i < 0 {
		return Env{}, false
	}
	rest := s[i+len(envBegin):]
	j := strings.Index(rest, envEnd)
	if j < 0 {
		return Env{}, false
	}
	e := Env{vars: map[string]string{}, keys: map[string]string{}}
	key := "" // the variable a continuation line belongs to, "" = drop it
	// The newlines around the block came from the echos, not from a value.
	for _, line := range strings.Split(strings.Trim(rest[:j], "\n"), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if envLine.MatchString(line) {
			k, v, _ := strings.Cut(line, "=")
			if !posixName.MatchString(k) {
				key = "" // a bash function: swallow it and its body
				continue
			}
			key = k
			e.Set(k, v)
			continue
		}
		if key != "" {
			e.Set(key, e.Get(key)+"\n"+line)
		}
	}
	// No PATH means the markers were echoed by something other than the
	// shell (a traced profile), or the shell printed nothing usable.
	if strings.TrimSpace(e.Get("PATH")) == "" {
		return Env{}, false
	}
	return e, true
}
