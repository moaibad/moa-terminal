//go:build !windows

package claude

import "testing"

// A Unix path is already what claude's rules match: absolute, POSIX, and
// with a single leading slash.
func TestPosixRulePath(t *testing.T) {
	for in, want := range map[string]string{
		"/Users/a b/.moa/state/attachments": "/Users/a b/.moa/state/attachments",
		"/Users/me/../me/.moa/state":        "/Users/me/.moa/state",
		"/Users/me/.moa/state/attachments/": "/Users/me/.moa/state/attachments",
	} {
		if got := posixRulePath(in); got != want {
			t.Errorf("posixRulePath(%q) = %q, want %q", in, got, want)
		}
	}
}
