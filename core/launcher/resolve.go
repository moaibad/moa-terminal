// Package launcher turns "run claude in this folder" into an exact executable
// path and a clean environment.
//
// Why a clean environment: moa_daemon may be started from a shell that is
// itself inside an agent (e.g. Claude Code sets CLAUDE_CODE_* vars). Agents
// inheriting those vars misbehave (spike S4: claude stopped writing its
// transcript). So sessions get the user's environment as Windows would build
// it for a fresh login, re-read from the registry every time.
package launcher

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

// Command is a resolved program plus arguments that must precede the user's.
type Command struct {
	Path     string
	Prefix   []string // e.g. ["/d","/c","x.cmd"] for cmd.exe, or [script] for node
	Resolved string   // human-readable description for logs/errors
}

// Env is an environment snapshot, case-insensitive on Windows and
// case-sensitive elsewhere, like the platforms themselves.
type Env struct {
	vars map[string]string // key: canonical (upper-case on Windows)
	keys map[string]string // canonical -> original spelling
}

func NewEnv(list []string) Env {
	e := Env{vars: map[string]string{}, keys: map[string]string{}}
	for _, kv := range list {
		i := strings.IndexByte(kv, '=')
		if i <= 0 { // skip "=C:=C:\..." pseudo vars
			continue
		}
		e.Set(kv[:i], kv[i+1:])
	}
	return e
}

// canon folds a name the way the platform does. Unix keeps PATH and Path
// apart; the GOOS test is constant-folded, so this stays a hot-path no-op.
func canon(k string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(k)
	}
	return k
}

func (e Env) Get(k string) string { return e.vars[canon(k)] }

func (e Env) Set(k, v string) {
	c := canon(k)
	e.vars[c] = v
	if _, ok := e.keys[c]; !ok {
		e.keys[c] = k
	}
}

func (e Env) Delete(k string) {
	c := canon(k)
	delete(e.vars, c)
	delete(e.keys, c)
}

// List renders KEY=VALUE pairs sorted by key (deterministic for tests).
func (e Env) List() []string {
	out := make([]string, 0, len(e.vars))
	for c, v := range e.vars {
		out = append(out, e.keys[c]+"="+v)
	}
	sort.Strings(out)
	return out
}

func (e Env) Clone() Env {
	n := Env{vars: make(map[string]string, len(e.vars)), keys: make(map[string]string, len(e.keys))}
	for k, v := range e.vars {
		n.vars[k] = v
	}
	for k, v := range e.keys {
		n.keys[k] = v
	}
	return n
}

// Resolve finds an executable named name. override (from device.json) wins.
func Resolve(name, override string, env Env) (Command, error) {
	path := strings.TrimSpace(override)
	if path == "" {
		p, err := lookPath(name, env.Get("PATH"), env.Get("PATHEXT"))
		if err != nil {
			return Command{}, err
		}
		path = p
	}
	return unwrapShim(path, env), nil
}

// npmShimTarget matches the line npm writes in *.cmd shims:
//
//	"%dp0%\node_modules\@anthropic-ai\claude-code\bin\claude.exe"   %*
var npmShimTarget = regexp.MustCompile(`"%~?dp0%?\\([^"]+)"`)

// unwrapShim follows npm .cmd shims to the real program. Running the .cmd via
// cmd.exe would make Ctrl+C ask "Terminate batch job (Y/N)?" inside the TUI.
func unwrapShim(path string, env Env) Command {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".cmd" && ext != ".bat" {
		return Command{Path: path, Resolved: path}
	}
	b, err := os.ReadFile(path)
	if err == nil {
		// Shims for JS bins run them through "%_prog%" (node), and the
		// script often has no extension (bin\opencode).
		viaNode := strings.Contains(string(b), "%_prog%")
		for _, m := range npmShimTarget.FindAllStringSubmatch(string(b), -1) {
			target := filepath.Join(filepath.Dir(path), m[1])
			if st, err := os.Stat(target); err != nil || st.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(target))
			// Standard shims start with IF EXIST "%dp0%\node.exe": that is
			// the interpreter, not the program.
			if strings.EqualFold(filepath.Base(target), "node.exe") {
				continue
			}
			switch {
			case ext == ".exe":
				return Command{Path: target, Resolved: target}
			case ext == ".js" || ext == ".mjs" || ext == ".cjs" || (ext == "" && viaNode):
				if node, ok := shimNode(path, env); ok {
					return Command{Path: node, Prefix: []string{target}, Resolved: node + " " + target}
				}
			}
		}
	}
	return cmdShim(path)
}

// shimNode picks the node a shim would run, as an absolute path: a bare
// "node" would be looked up relative to the project folder by the PTY
// starter, so a node.exe planted in a project would run.
func shimNode(shim string, env Env) (string, bool) {
	if p := filepath.Join(filepath.Dir(shim), "node.exe"); isExecutable(p) {
		return p, true
	}
	p, err := lookPath("node", env.Get("PATH"), env.Get("PATHEXT"))
	if err != nil || !filepath.IsAbs(p) {
		return "", false
	}
	return p, true
}

func cmdShim(path string) Command {
	comspec := os.Getenv("ComSpec")
	if comspec == "" {
		comspec = `C:\Windows\System32\cmd.exe`
	}
	return Command{Path: comspec, Prefix: []string{"/d", "/c", path}, Resolved: "cmd /c " + path}
}
