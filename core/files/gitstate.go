package files

import (
	"bytes"
	"context"
	"strings"
	"time"

	"moa/core/launcher"
)

const statusBudget = 10 * time.Second

// Status is what git says about a project folder: every changed path with
// its letter, and the paths git ignores (whole folders collapsed, so one
// node_modules is one entry and not forty thousand). Nil where the folder
// is not a repository, or git is not installed — the tree still lists.
type Status struct {
	Letters map[string]string // path, relative with forward slashes
	Ignored map[string]bool
}

// ReadStatus asks git once for the whole folder. One call for the lot is
// cheaper than one per directory the user opens, and the answer is small:
// git names only what changed.
func ReadStatus(ctx context.Context, dir string) *Status {
	env := launcher.UserEnv()
	git, err := launcher.Resolve("git", "", env)
	if err != nil {
		return nil
	}
	// Reading must not take the index lock: the agent in the tab is very
	// likely running git in the same folder at the same moment.
	env.Set("GIT_OPTIONAL_LOCKS", "0")
	ctx, cancel := context.WithTimeout(ctx, statusBudget)
	defer cancel()

	out, ok := gitOut(ctx, git, env, dir, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored=no")
	if !ok {
		return nil // not a repository
	}
	s := &Status{Letters: parsePorcelain(out), Ignored: map[string]bool{}}
	// --directory collapses an ignored folder to its own name, so this
	// stays small even next to node_modules.
	if ig, ok := gitOut(ctx, git, env, dir, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "-z"); ok {
		for _, p := range strings.Split(ig, "\x00") {
			if p = strings.TrimSuffix(p, "/"); p != "" {
				s.Ignored[p] = true
			}
		}
	}
	return s
}

func gitOut(ctx context.Context, git launcher.Command, env launcher.Env, dir string, args ...string) (string, bool) {
	cmd := launcher.Exec(ctx, git, args, env, dir)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := launcher.Run(cmd); err != nil {
		return "", false
	}
	return out.String(), true
}

// parsePorcelain reads `git status --porcelain=v1 -z`: two status letters,
// a space, the path, NUL — and for a rename or copy the old path as a
// field of its own straight after, which is skipped.
func parsePorcelain(out string) map[string]string {
	letters := map[string]string{}
	fields := strings.Split(out, "\x00")
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if len(f) < 4 || f[2] != ' ' {
			continue
		}
		x, y, p := f[0], f[1], f[3:]
		if x == 'R' || x == 'C' {
			i++ // the path it came from
		}
		letters[p] = letter(x, y)
	}
	return letters
}

// letter is the one character a row shows. The worktree's state wins over
// the index's, since that is what the user is looking at on disk.
func letter(x, y byte) string {
	switch {
	case x == '?' && y == '?':
		return "?"
	case x == 'R' || y == 'R':
		return "R"
	case y != ' ':
		return strings.ToUpper(string(y))
	default:
		return strings.ToUpper(string(x))
	}
}

// of is the letter for one entry. A folder takes the roll-up of what is
// under it, so a change can never hide inside a folder that is shut.
func (s *Status) of(rel string, dir bool) string {
	if s == nil {
		return ""
	}
	if !dir {
		return s.Letters[rel]
	}
	prefix := rel + "/"
	for p := range s.Letters {
		if strings.HasPrefix(p, prefix) {
			return "M"
		}
	}
	return ""
}

// ignores reports that git ignores rel, or any folder above it that git
// collapsed into one entry.
func (s *Status) ignores(rel string) bool {
	if s == nil || rel == "" {
		return false
	}
	if s.Ignored[rel] {
		return true
	}
	for i := strings.LastIndexByte(rel, '/'); i > 0; i = strings.LastIndexByte(rel[:i], '/') {
		if s.Ignored[rel[:i]] {
			return true
		}
	}
	return false
}
