package git

import (
	"strings"
	"testing"
)

// z joins records the way `git status --porcelain=v2 -z` does.
func z(recs ...string) string { return strings.Join(recs, "\x00") + "\x00" }

func TestParseStateReadsTheBranchAndHowFarApartItIs(t *testing.T) {
	s := parseState(z(
		"# branch.oid d365fa4c0ffee",
		"# branch.head main",
		"# branch.upstream origin/main",
		"# branch.ab +1 -2",
	))
	if !s.Repo || s.Branch != "main" || s.Detached {
		t.Fatalf("%+v", s)
	}
	if s.Upstream != "origin/main" || s.Ahead != 1 || s.Behind != 2 {
		t.Fatalf("upstream %q ahead %d behind %d", s.Upstream, s.Ahead, s.Behind)
	}
	if len(s.Changes) != 0 {
		t.Fatalf("changes %+v", s.Changes)
	}
}

func TestParseStateKnowsADetachedHead(t *testing.T) {
	s := parseState(z("# branch.oid d365fa4", "# branch.head (detached)"))
	if !s.Detached || s.Branch != "" {
		t.Fatalf("%+v", s)
	}
}

func TestParseStateSortsEveryKindOfChange(t *testing.T) {
	s := parseState(z(
		"# branch.head main",
		"1 .M N... 100644 100644 100644 aaa bbb core/files/module.go",
		"1 A. N... 000000 100644 100644 000000 ccc core/files/dir.go",
		"2 R. N... 100644 100644 100644 ddd eee R100 proto/files.go",
		"proto/old.go",
		"u UU N... 100644 100644 100644 100644 fff ggg hhh app/webpane/pane.go",
		"? docs/features/files.md",
	))
	want := []struct {
		path, status     string
		staged, unstaged bool
	}{
		{"app/webpane/pane.go", "U", true, true},
		{"core/files/dir.go", "A", true, false},
		{"core/files/module.go", "M", false, true},
		{"docs/features/files.md", "?", false, true},
		{"proto/files.go", "R", true, false},
	}
	if len(s.Changes) != len(want) {
		t.Fatalf("got %d changes: %+v", len(s.Changes), s.Changes)
	}
	for i, w := range want {
		c := s.Changes[i]
		if c.Path != w.path || c.Status != w.status || c.Staged != w.staged || c.Unstaged != w.unstaged {
			t.Errorf("%d: %+v, want %v", i, c, w)
		}
	}
	// The path a rename came from is a record of its own, never an entry.
	if s.Changes[4].Orig != "proto/old.go" {
		t.Errorf("rename came from %q", s.Changes[4].Orig)
	}
	if s.Conflicts != 1 {
		t.Errorf("conflicts %d", s.Conflicts)
	}
}

func TestPathsWithSpacesSurviveWhole(t *testing.T) {
	s := parseState(z("1 .M N... 100644 100644 100644 aaa bbb docs/a file with spaces.md"))
	if len(s.Changes) != 1 || s.Changes[0].Path != "docs/a file with spaces.md" {
		t.Fatalf("%+v", s.Changes)
	}
}

func TestPathsAndRefsFromThePanelAreChecked(t *testing.T) {
	for _, bad := range [][]string{{}, {""}, {"-rf"}, {"../../etc/passwd"}, {"/etc/passwd"}, {"a\x00b"}, {`a\b`}} {
		if _, err := safePaths(bad); err == nil {
			t.Errorf("%q was let through", bad)
		}
	}
	if got, err := safePaths([]string{" core/files/dir.go "}); err != nil || got[0] != "core/files/dir.go" {
		t.Fatalf("safePaths = %v, %v", got, err)
	}
	for _, bad := range []string{"", "-x", "/main", "main/", "a..b", "a b", "a~1", "re:f", "a?", "a*"} {
		if _, err := safeRef(bad); err == nil {
			t.Errorf("%q was accepted as a branch name", bad)
		}
	}
	if got, err := safeRef("feature/files-panel"); err != nil || got != "feature/files-panel" {
		t.Fatalf("safeRef = %q, %v", got, err)
	}
}

func TestGitsOwnWordsAreKeptButShortened(t *testing.T) {
	long := strings.Repeat("line\n", 20)
	if got := said(long, ""); strings.Count(got, "\n") != 6 {
		t.Fatalf("kept %d lines", strings.Count(got, "\n")+1)
	}
	if got := said("", "fatal: not a git repository"); got != "fatal: not a git repository" {
		t.Fatalf("got %q", got)
	}
}
