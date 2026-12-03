package git

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"moa/proto"
)

// State is what the Git tab shows at rest. One `git status
// --porcelain=v2 --branch` answers the lot: the branch, its upstream, how
// far apart they are, and every path git has something to say about.
//
// A folder that is not a repository is not an error — plenty of project
// folders are not — so it comes back with Repo false and nothing else.
func State(ctx context.Context, dir string) (proto.GitState, error) {
	r, err := open(dir)
	if err != nil {
		return proto.GitState{}, err
	}
	// --untracked-files=all, not the default: git would otherwise name a
	// whole new folder as one entry, and a panel whose point is ticking
	// files one by one cannot stage "core/".
	out, err := r.run(ctx, readBudget, "status", "--porcelain=v2", "--branch", "-z", "--untracked-files=all")
	if err != nil {
		return proto.GitState{}, nil // no repository here, which is fine
	}
	return parseState(out), nil
}

// parseState reads `git status --porcelain=v2 --branch -z`. The records
// are NUL-separated, and a rename's old path is a record of its own right
// after the new one, which is why this walks the slice by index.
func parseState(out string) proto.GitState {
	s := proto.GitState{Repo: true, Changes: []proto.GitChange{}}
	recs := fields(out)
	for i := 0; i < len(recs); i++ {
		rec := recs[i]
		switch {
		case strings.HasPrefix(rec, "# "):
			header(&s, strings.TrimPrefix(rec, "# "))
		case strings.HasPrefix(rec, "? "):
			s.Changes = append(s.Changes, proto.GitChange{Path: rec[2:], Status: "?", Unstaged: true})
		case strings.HasPrefix(rec, "1 "):
			if c, ok := tracked(rec, 8); ok {
				s.Changes = append(s.Changes, c)
			}
		case strings.HasPrefix(rec, "2 "):
			c, ok := tracked(rec, 9)
			if !ok {
				continue
			}
			c.Status = "R"
			if i+1 < len(recs) {
				i++
				c.Orig = recs[i]
			}
			s.Changes = append(s.Changes, c)
		case strings.HasPrefix(rec, "u "):
			if c, ok := tracked(rec, 10); ok {
				c.Status, c.Staged, c.Unstaged = "U", true, true
				s.Changes = append(s.Changes, c)
				s.Conflicts++
			}
		}
	}
	sort.Slice(s.Changes, func(a, b int) bool { return s.Changes[a].Path < s.Changes[b].Path })
	if len(s.Changes) > proto.MaxChanges {
		s.Changes = s.Changes[:proto.MaxChanges]
		s.Truncated = true
	}
	return s
}

func header(s *proto.GitState, line string) {
	key, val, _ := strings.Cut(line, " ")
	switch key {
	case "branch.head":
		if val == "(detached)" {
			s.Detached = true
		} else {
			s.Branch = val
		}
	case "branch.upstream":
		s.Upstream = val
	case "branch.ab":
		// "+2 -1": ahead of the upstream by two, behind it by one.
		ahead, behind, _ := strings.Cut(val, " ")
		s.Ahead, _ = strconv.Atoi(strings.TrimPrefix(ahead, "+"))
		s.Behind, _ = strconv.Atoi(strings.TrimPrefix(behind, "-"))
	}
}

// tracked reads one changed-entry record. skip is how many space-separated
// fields come before the path, which differs per record type; the path
// itself is taken whole, since it may hold spaces.
func tracked(rec string, skip int) (proto.GitChange, bool) {
	xy, path := rec[2:4], after(rec, skip)
	if len(xy) != 2 || path == "" {
		return proto.GitChange{}, false
	}
	c := proto.GitChange{Path: path, Staged: xy[0] != '.', Unstaged: xy[1] != '.'}
	switch {
	case xy[1] != '.':
		c.Status = strings.ToUpper(string(xy[1]))
	default:
		c.Status = strings.ToUpper(string(xy[0]))
	}
	return c, c.Staged || c.Unstaged
}

// after is everything past the nth space, so a path with spaces in it
// survives whole.
func after(rec string, n int) string {
	for i := 0; i < n; i++ {
		_, rest, ok := strings.Cut(rec, " ")
		if !ok {
			return ""
		}
		rec = rest
	}
	return rec
}
