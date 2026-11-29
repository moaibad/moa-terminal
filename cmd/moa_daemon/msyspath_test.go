package main

import (
	"errors"
	"testing"
)

func TestUndoMSYSPath(t *testing.T) {
	env := func(v string) func(string) string { return func(string) string { return v } }
	cyg := func(p string) (string, error) {
		switch p {
		case "C:/Program Files/Git/settings":
			return "/settings\n", nil
		case "C:/Users/me/page.html":
			return "/c/Users/me/page.html\n", nil
		}
		return "", errors.New("no cygpath")
	}
	cases := []struct {
		msys, in, want string
	}{
		{"MINGW64", "C:/Program Files/Git/settings", "/settings"},
		{"MINGW64", "C:/Users/me/page.html", "C:/Users/me/page.html"},
		{"MINGW64", "http://localhost:3000/x", "http://localhost:3000/x"},
		{"", "C:/Program Files/Git/settings", "C:/Program Files/Git/settings"},
		{"MINGW64", "D:/elsewhere", "D:/elsewhere"},
	}
	for _, c := range cases {
		if got := undoMSYSPath(c.in, env(c.msys), cyg); got != c.want {
			t.Errorf("%q (MSYSTEM=%q) = %q, want %q", c.in, c.msys, got, c.want)
		}
	}
}
