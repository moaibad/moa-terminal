package git

import (
	"context"
	"strings"

	"moa/proto"
)

// maxBranches bounds the switcher's list; it has a filter box for the rest.
const maxBranches = 300

// Branches lists the local branches and the remote ones, most recently
// committed to first, each with the subject of its last commit so the
// switcher says what a branch is and not only what it is called.
func Branches(ctx context.Context, dir string) (proto.GitBranches, error) {
	r, err := open(dir)
	if err != nil {
		return proto.GitBranches{}, err
	}
	const format = "%(refname:short)%00%(HEAD)%00%(objecttype)%00%(contents:subject)"
	out, err := r.run(ctx, readBudget, "for-each-ref", "--sort=-committerdate", "--count", "400", "--format", format, "refs/heads", "refs/remotes")
	if err != nil {
		return proto.GitBranches{}, err
	}
	b := proto.GitBranches{Branches: []proto.GitBranch{}}
	for _, line := range strings.Split(out, "\n") {
		parts := strings.Split(strings.TrimRight(line, "\r"), "\x00")
		if len(parts) < 4 || parts[0] == "" {
			continue
		}
		// refs/remotes/origin/HEAD is a pointer, not a branch to switch to.
		if parts[2] != "commit" || strings.HasSuffix(parts[0], "/HEAD") {
			continue
		}
		br := proto.GitBranch{Name: parts[0], Current: parts[1] == "*", Head: parts[3], Remote: strings.Contains(parts[0], "/")}
		if br.Current {
			b.Current = br.Name
		}
		b.Branches = append(b.Branches, br)
		if len(b.Branches) == maxBranches {
			break
		}
	}
	if b.Current == "" {
		b.Detached = true
	}
	return b, nil
}

// Switch checks out a branch, making it first when create is set. A name
// the switcher took from the remote list ("origin/main") is switched to by
// its short name, which is how git sets up the tracking branch for it.
func Switch(ctx context.Context, dir string, p proto.GitSwitch) (string, error) {
	r, err := open(dir)
	if err != nil {
		return "", err
	}
	name, err := safeRef(p.Branch)
	if err != nil {
		return "", err
	}
	if p.Create {
		args := []string{"switch", "--create", name}
		if p.From != "" {
			from, err := safeRef(p.From)
			if err != nil {
				return "", err
			}
			args = append(args, from)
		}
		return r.run(ctx, readBudget, args...)
	}
	if short, ok := withoutRemote(ctx, r, name); ok {
		name = short
	}
	return r.run(ctx, readBudget, "switch", name)
}

// withoutRemote turns "origin/main" into "main" when origin really is a
// remote here, so switching to a branch listed under one starts tracking
// it rather than landing on a detached head.
func withoutRemote(ctx context.Context, r runner, name string) (string, bool) {
	remote, rest, ok := strings.Cut(name, "/")
	if !ok {
		return "", false
	}
	out, err := r.run(ctx, readBudget, "remote")
	if err != nil {
		return "", false
	}
	for _, line := range strings.Fields(out) {
		if line == remote {
			return rest, true
		}
	}
	return "", false
}
