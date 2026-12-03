// Package git is the session's project folder as git sees it: what
// changed, which branch, and the few commands the Folder panel's Git tab
// offers. moa runs the user's own git binary; it never speaks the
// protocol itself, and it never invents a commit, a branch or a remote.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"moa/core/launcher"
)

const (
	// readBudget is for the calls that only look at the folder.
	readBudget = 10 * time.Second
	// netBudget is for fetch, pull and push, which talk to a server. It
	// is generous but finite: a hung connection must not wedge the panel.
	netBudget = 3 * time.Minute
)

// ErrNoGit is the folder having no git to run, or being no repository.
var ErrNoGit = errors.New("git: this folder is not a git repository")

type runner struct {
	cmd launcher.Command
	env launcher.Env
	dir string
}

// open prepares to run git in dir. Reading never takes the index lock,
// because the agent in the tab is very likely running git there too.
func open(dir string) (runner, error) {
	if dir == "" {
		return runner{}, errors.New("git: this session has no project folder")
	}
	env := launcher.UserEnv()
	cmd, err := launcher.Resolve("git", "", env)
	if err != nil {
		return runner{}, errors.New("git: no git on this machine")
	}
	env.Set("GIT_OPTIONAL_LOCKS", "0")
	// Nothing moa runs may stop to ask for a password or a passphrase:
	// there is no terminal behind the panel to answer on, and the call
	// would hang until its budget ran out. A remote that needs one fails
	// instead, and says so in git's own words.
	env.Set("GIT_TERMINAL_PROMPT", "0")
	env.Delete("GIT_ASKPASS")
	env.Delete("SSH_ASKPASS")
	env.Set("GIT_CONFIG_PARAMETERS", "'core.fsmonitor=false'")
	return runner{cmd: cmd, env: env, dir: dir}, nil
}

// run returns git's standard output, and an error carrying what git said
// on standard error — the panel shows that text as it is, since git
// explains a refusal better than moa could paraphrase it.
func (r runner) run(ctx context.Context, budget time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	cmd := launcher.Exec(ctx, r.cmd, args, r.env, r.dir)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := launcher.Run(cmd)
	if err == nil {
		return out.String(), nil
	}
	if ctx.Err() != nil {
		return out.String(), fmt.Errorf("git %s: took too long", args[0])
	}
	if said := said(errb.String(), out.String()); said != "" {
		return out.String(), errors.New(said)
	}
	return out.String(), fmt.Errorf("git %s: %w", args[0], err)
}

// said trims git's own message down to the first few lines: enough to
// explain, short enough for a panel.
func said(stderr, stdout string) string {
	text := strings.TrimSpace(stderr)
	if text == "" {
		text = strings.TrimSpace(stdout)
	}
	if text == "" {
		return ""
	}
	lines := strings.Split(text, "\n")
	if len(lines) > 6 {
		lines = append(lines[:6], "…")
	}
	return strings.Join(lines, "\n")
}

// fields splits git's -z output, dropping the empty tail.
func fields(out string) []string {
	parts := strings.Split(out, "\x00")
	if n := len(parts); n > 0 && parts[n-1] == "" {
		parts = parts[:n-1]
	}
	return parts
}

// safePaths checks the paths a panel sent before they reach a git command
// line. They are input like any other: a leading "-" would be read as an
// option, and "../" would act on a folder the panel never showed. Every
// call that takes paths also passes "--" before them.
func safePaths(paths []string) ([]string, error) {
	if len(paths) == 0 {
		return nil, errors.New("git: no files given")
	}
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" || strings.HasPrefix(p, "-") || strings.ContainsRune(p, 0) {
			return nil, fmt.Errorf("git: %q is not a path in this folder", p)
		}
		if strings.HasPrefix(p, "/") || strings.Contains(p, `\`) {
			return nil, fmt.Errorf("git: %q is not a path in this folder", p)
		}
		for _, seg := range strings.Split(p, "/") {
			if seg == ".." {
				return nil, fmt.Errorf("git: %q is not a path in this folder", p)
			}
		}
		out = append(out, p)
	}
	return out, nil
}

// safeRef checks a branch name before it reaches a command line, for the
// same reasons as safePaths.
func safeRef(name string) (string, error) {
	name = strings.TrimSpace(name)
	bad := name == "" || strings.HasPrefix(name, "-") || strings.HasPrefix(name, "/") ||
		strings.HasSuffix(name, "/") || strings.Contains(name, "..") ||
		strings.ContainsAny(name, " \t\n~^:?*[\\") || strings.ContainsRune(name, 0)
	if bad {
		return "", fmt.Errorf("git: %q is not a branch name", name)
	}
	return name, nil
}
