//go:build !windows

package agy

import "testing"

// On Unix the drive-letter cases never come up; what has to match is agy's
// file:// form, percent escapes and a trailing slash against a plain path.
func TestNormDir(t *testing.T) {
	want := normDir("/Users/acerf/Code/moa")
	for _, in := range []string{
		"/Users/acerf/Code/moa/",
		"file:///Users/acerf/Code/moa",
		"/Users/acerf/Code/../Code/moa",
		"  /Users/acerf/Code/moa  ",
	} {
		if got := normDir(in); got != want {
			t.Errorf("normDir(%q) = %q, want %q", in, got, want)
		}
	}
	if normDir("file:///Users/a%20b/Code") != normDir("/Users/a b/Code") {
		t.Error("percent escape mismatch")
	}
	// Different folders must stay different.
	if normDir("/Users/a/Code") == normDir("/Users/b/Code") {
		t.Error("different folders compared equal")
	}
}
