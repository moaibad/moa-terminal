package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"moa/proto"
)

// Stage puts the paths in the index, or takes them out of it. "add -A"
// so a deletion is staged as a deletion rather than skipped.
func Stage(ctx context.Context, dir string, p proto.GitStage) (string, error) {
	r, err := open(dir)
	if err != nil {
		return "", err
	}
	paths, err := safePaths(p.Paths)
	if err != nil {
		return "", err
	}
	args := []string{"restore", "--staged", "--"}
	if p.Stage {
		args = []string{"add", "-A", "--"}
	}
	return r.run(ctx, readBudget, append(args, paths...)...)
}

// Discard throws uncommitted work away: a tracked file goes back to what
// the index holds, an untracked one is removed from the disk. There is no
// undo for either, which is why the panel asks first and names the files.
func Discard(ctx context.Context, dir string, paths []string) (string, error) {
	r, err := open(dir)
	if err != nil {
		return "", err
	}
	clean, err := safePaths(paths)
	if err != nil {
		return "", err
	}
	state, err := State(ctx, dir)
	if err != nil {
		return "", err
	}
	untracked := map[string]bool{}
	for _, c := range state.Changes {
		if c.Status == "?" {
			untracked[c.Path] = true
		}
	}
	var restore []string
	var out strings.Builder
	for _, p := range clean {
		if !untracked[p] {
			restore = append(restore, p)
			continue
		}
		// git has nothing to restore an untracked file to, so removing it
		// is the only way to discard it — and the reason for the warning.
		if err := os.RemoveAll(filepath.Join(dir, filepath.FromSlash(p))); err != nil {
			return out.String(), err
		}
		out.WriteString("removed " + p + "\n")
	}
	if len(restore) == 0 {
		return out.String(), nil
	}
	said, err := r.run(ctx, readBudget, append([]string{"restore", "--staged", "--worktree", "--"}, restore...)...)
	return out.String() + said, err
}

// Commit commits what is staged, and pushes straight after when asked, so
// the common pair is one button. Nothing is staged on the user's behalf:
// what the tab shows ticked is what goes in.
func Commit(ctx context.Context, dir string, p proto.GitCommitParams) (string, error) {
	r, err := open(dir)
	if err != nil {
		return "", err
	}
	msg := strings.TrimSpace(p.Message)
	if msg == "" {
		return "", errors.New("git: a commit needs a message")
	}
	out, err := r.run(ctx, readBudget, "commit", "-m", msg)
	if err != nil || !p.Push {
		return out, err
	}
	pushed, err := Push(ctx, dir)
	return strings.TrimRight(out, "\n") + "\n" + pushed, err
}
