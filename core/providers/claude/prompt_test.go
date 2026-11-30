package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppendPromptMergesMoaAndTheUser(t *testing.T) {
	state, cfg := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(cfg, userPromptFile), []byte("always answer in haiku"), 0o644); err != nil {
		t.Fatal(err)
	}
	path, err := appendPrompt(state, cfg, "# moa\n\nthe browser command")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if !strings.Contains(got, "the browser command") || !strings.Contains(got, "always answer in haiku") {
		t.Fatalf("one of the two texts was dropped:\n%s", got)
	}
	// moa's kit first: the user's text reads as an addition to it.
	if strings.Index(got, "the browser command") > strings.Index(got, "haiku") {
		t.Errorf("the user's text came first:\n%s", got)
	}
}

func TestAppendPromptWithoutAUserFile(t *testing.T) {
	path, err := appendPrompt(t.TempDir(), t.TempDir(), "# moa")
	if err != nil {
		t.Fatal(err)
	}
	if path == "" {
		t.Fatal("moa's own instructions were dropped")
	}
}

func TestAppendPromptWritesNothingWhenThereIsNothing(t *testing.T) {
	path, err := appendPrompt(t.TempDir(), t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if path != "" {
		t.Fatalf("wrote %q for an empty prompt", path)
	}
}
