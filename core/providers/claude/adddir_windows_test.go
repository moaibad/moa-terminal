//go:build windows

package claude

import "testing"

func TestPosixRulePath(t *testing.T) {
	if got := posixRulePath(`C:\Users\a b\.moa\state\attachments`); got != "//c/Users/a b/.moa/state/attachments" {
		t.Fatalf("%q", got)
	}
}
