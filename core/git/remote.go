package git

import "context"

// Fetch brings the remote's refs up to date without touching the working
// tree, so the ahead/behind counts mean something.
func Fetch(ctx context.Context, dir string) (string, error) {
	r, err := open(dir)
	if err != nil {
		return "", err
	}
	return r.run(ctx, netBudget, "fetch", "--prune")
}

// Pull is --ff-only on purpose. A plain pull would merge or rebase
// depending on config the user may never have set, and either one can
// leave a half-finished state that a side panel is the wrong place to
// get out of. Fast-forward or a clear refusal in git's own words.
func Pull(ctx context.Context, dir string) (string, error) {
	r, err := open(dir)
	if err != nil {
		return "", err
	}
	return r.run(ctx, netBudget, "pull", "--ff-only")
}

// Push sends the branch, setting its upstream the first time so the user
// does not have to know that git wants --set-upstream once.
func Push(ctx context.Context, dir string) (string, error) {
	r, err := open(dir)
	if err != nil {
		return "", err
	}
	state, err := State(ctx, dir)
	if err != nil {
		return "", err
	}
	if state.Detached || state.Branch == "" {
		return "", ErrDetached
	}
	if state.Upstream == "" {
		return r.run(ctx, netBudget, "push", "--set-upstream", "origin", state.Branch)
	}
	return r.run(ctx, netBudget, "push")
}
