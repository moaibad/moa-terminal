package providers

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestAddDirArgsOnlyExisting(t *testing.T) {
	have := t.TempDir()
	missing := filepath.Join(have, "missing")
	got := AddDirArgs([]string{missing, have})
	if want := []string{"--add-dir", have}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := AddDirArgs(nil); got != nil {
		t.Fatalf("got %q for no dirs", got)
	}
}
