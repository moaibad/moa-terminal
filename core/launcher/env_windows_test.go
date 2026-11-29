//go:build windows

package launcher

import "testing"

// Windows folds variable names, and keeps the spelling it first saw.
func TestEnvCaseInsensitive(t *testing.T) {
	e := NewEnv([]string{"Path=a"})
	if e.Get("PATH") != "a" {
		t.Fatal("case-insensitive get")
	}
	e.Set("PATH", "b")
	if l := e.List(); len(l) != 1 || l[0] != "Path=b" {
		t.Fatalf("list: %v", l)
	}
}
