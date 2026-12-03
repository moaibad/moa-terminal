package git

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"moa/proto"
)

// ErrDetached is pushing with no branch to push.
var ErrDetached = errors.New("git: HEAD is not on a branch")

const defaultLog = 20

// Log is the last commits of the current branch, for the history under
// the switcher.
func Log(ctx context.Context, dir string, limit int) ([]proto.GitCommit, error) {
	r, err := open(dir)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = defaultLog
	}
	// A unit separator between the fields, a NUL between the commits: a
	// subject can hold anything else.
	out, err := r.run(ctx, readBudget, "log", "-z", "--max-count", strconv.Itoa(limit), "--format=%h%x1f%s%x1f%an%x1f%cI")
	if err != nil {
		return []proto.GitCommit{}, nil // a repository with no commits yet
	}
	commits := []proto.GitCommit{}
	for _, rec := range fields(out) {
		f := strings.Split(strings.TrimPrefix(rec, "\n"), "\x1f")
		if len(f) < 4 {
			continue
		}
		c := proto.GitCommit{Sha: f[0], Subject: f[1], Author: f[2]}
		if when, err := time.Parse(time.RFC3339, f[3]); err == nil {
			c.When = when
		}
		commits = append(commits, c)
	}
	return commits, nil
}
