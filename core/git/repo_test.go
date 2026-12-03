package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"moa/proto"
)

// repo makes a real repository with one commit in it. These tests run the
// git the machine has: the parsers are tested on their own above, and this
// is for the arguments, which only a real git can judge.
func repo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git on this machine")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-b", "main")
	// Local config only, so whatever the machine's own gitconfig says
	// about names, signing or hooks cannot make the test flap.
	run("config", "user.name", "moa test")
	run("config", "user.email", "test@example.invalid")
	run("config", "commit.gpgsign", "false")
	writeFile(t, dir, "README.md", "one\n")
	run("add", "-A")
	run("commit", "-m", "first")
	return dir
}

func writeFile(t *testing.T, dir, rel, text string) {
	t.Helper()
	abs := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestStateSeesTheBranchAndWhatChanged(t *testing.T) {
	dir, ctx := repo(t), context.Background()
	s, err := State(ctx, dir)
	if err != nil || !s.Repo || s.Branch != "main" || len(s.Changes) != 0 {
		t.Fatalf("%+v %v", s, err)
	}

	writeFile(t, dir, "README.md", "one\ntwo\n")
	writeFile(t, dir, "core/new.go", "package core\n")
	s, err = State(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]proto.GitChange{}
	for _, c := range s.Changes {
		by[c.Path] = c
	}
	if c := by["README.md"]; c.Status != "M" || c.Staged || !c.Unstaged {
		t.Errorf("README.md: %+v", c)
	}
	if c := by["core/new.go"]; c.Status != "?" {
		t.Errorf("core/new.go: %+v", c)
	}
}

func TestStageThenCommitThenLog(t *testing.T) {
	dir, ctx := repo(t), context.Background()
	writeFile(t, dir, "README.md", "one\ntwo\n")

	if _, err := Stage(ctx, dir, proto.GitStage{Paths: []string{"README.md"}, Stage: true}); err != nil {
		t.Fatal(err)
	}
	s, _ := State(ctx, dir)
	if len(s.Changes) != 1 || !s.Changes[0].Staged {
		t.Fatalf("after staging: %+v", s.Changes)
	}
	// Taking it back out again leaves the change on disk, unstaged.
	if _, err := Stage(ctx, dir, proto.GitStage{Paths: []string{"README.md"}, Stage: false}); err != nil {
		t.Fatal(err)
	}
	if s, _ := State(ctx, dir); s.Changes[0].Staged {
		t.Fatalf("still staged: %+v", s.Changes)
	}

	if _, err := Commit(ctx, dir, proto.GitCommitParams{Message: "nothing staged"}); err == nil {
		t.Fatal("a commit with nothing staged was allowed")
	}
	if _, err := Commit(ctx, dir, proto.GitCommitParams{Message: ""}); err == nil {
		t.Fatal("a commit with no message was allowed")
	}

	_, _ = Stage(ctx, dir, proto.GitStage{Paths: []string{"README.md"}, Stage: true})
	if _, err := Commit(ctx, dir, proto.GitCommitParams{Message: "Files: a second line"}); err != nil {
		t.Fatal(err)
	}
	if s, _ := State(ctx, dir); len(s.Changes) != 0 {
		t.Fatalf("still dirty: %+v", s.Changes)
	}
	log, err := Log(ctx, dir, 10)
	if err != nil || len(log) != 2 || log[0].Subject != "Files: a second line" {
		t.Fatalf("%v %v", log, err)
	}
	if log[0].Sha == "" || log[0].When.IsZero() || log[0].Author != "moa test" {
		t.Fatalf("%+v", log[0])
	}
}

func TestBranchesAndSwitch(t *testing.T) {
	dir, ctx := repo(t), context.Background()
	b, err := Branches(ctx, dir)
	if err != nil || b.Current != "main" || len(b.Branches) != 1 || b.Branches[0].Head != "first" {
		t.Fatalf("%+v %v", b, err)
	}
	if _, err := Switch(ctx, dir, proto.GitSwitch{Branch: "files-panel", Create: true}); err != nil {
		t.Fatal(err)
	}
	if s, _ := State(ctx, dir); s.Branch != "files-panel" {
		t.Fatalf("on %q", s.Branch)
	}
	if _, err := Switch(ctx, dir, proto.GitSwitch{Branch: "main"}); err != nil {
		t.Fatal(err)
	}
	if s, _ := State(ctx, dir); s.Branch != "main" {
		t.Fatalf("on %q", s.Branch)
	}
	// A name that would be read as an option never reaches the command line.
	if _, err := Switch(ctx, dir, proto.GitSwitch{Branch: "--orphan"}); err == nil {
		t.Fatal("--orphan was accepted as a branch name")
	}
}

func TestDiscardPutsBackTrackedWorkAndRemovesUntracked(t *testing.T) {
	dir, ctx := repo(t), context.Background()
	writeFile(t, dir, "README.md", "ruined\n")
	writeFile(t, dir, "scratch.txt", "throwaway\n")

	if _, err := Discard(ctx, dir, []string{"README.md", "scratch.txt"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "README.md")); string(got) != "one\n" {
		t.Fatalf("README.md is %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "scratch.txt")); !os.IsNotExist(err) {
		t.Fatal("the untracked file is still there")
	}
	if s, _ := State(ctx, dir); len(s.Changes) != 0 {
		t.Fatalf("still dirty: %+v", s.Changes)
	}
}

func TestAFolderThatIsNoRepositorySaysSoQuietly(t *testing.T) {
	s, err := State(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("a plain folder was an error: %v", err)
	}
	if s.Repo {
		t.Fatal("a plain folder was called a repository")
	}
}
