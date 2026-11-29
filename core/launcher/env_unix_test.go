//go:build !windows

package launcher

import "testing"

// Unix keeps names apart: PATH and Path are two variables, as the kernel
// and every shell treat them.
func TestEnvCaseSensitive(t *testing.T) {
	e := NewEnv([]string{"Path=a", "PATH=b"})
	if got := e.Get("PATH"); got != "b" {
		t.Errorf(`Get("PATH") = %q, want "b"`, got)
	}
	if got := e.Get("Path"); got != "a" {
		t.Errorf(`Get("Path") = %q, want "a"`, got)
	}
	if l := e.List(); len(l) != 2 {
		t.Fatalf("list: %v", l)
	}
	e.Delete("Path")
	if got := e.Get("PATH"); got != "b" {
		t.Errorf("Delete took the wrong one: PATH = %q", got)
	}
}
