package main

import (
	"strings"
	"testing"
)

func env(pairs map[string]string) func(string) string {
	return func(k string) string { return pairs[k] }
}

func TestParseCanvasArgs(t *testing.T) {
	tab := env(map[string]string{"MOA_SESSION_ID": "s1"})
	cases := []struct {
		argv  []string
		check func(a canvasArgs) string
	}{
		{[]string{}, func(a canvasArgs) string {
			if !a.help {
				return "a bare command should print help"
			}
			return ""
		}},
		{[]string{"--help"}, func(a canvasArgs) string {
			if !a.help {
				return "no help"
			}
			return ""
		}},
		{[]string{"list"}, func(a canvasArgs) string {
			if a.action != "list" || a.session != "s1" {
				return "action/session wrong"
			}
			return ""
		}},
		// Agents leave a title unquoted: everything left is the title.
		{[]string{"new", "Files", "and", "Git"}, func(a canvasArgs) string {
			if a.title != "Files and Git" || a.asPage || a.separate {
				return "title = " + a.title
			}
			return ""
		}},
		{[]string{"new", "--separate", "Second", "go"}, func(a canvasArgs) string {
			if !a.separate || a.title != "Second go" {
				return "separate/title wrong: " + a.title
			}
			return ""
		}},
		// A flag may sit after the words as well as before them.
		{[]string{"new", "Side", "bar", "--page"}, func(a canvasArgs) string {
			if !a.asPage || a.title != "Side bar" {
				return "page/title wrong: " + a.title
			}
			return ""
		}},
		{[]string{"new", "--page", "--canvas", "deck", "Sidebar"}, func(a canvasArgs) string {
			if a.canvas != "deck" || a.title != "Sidebar" {
				return "canvas/title wrong"
			}
			return ""
		}},
		{[]string{"new", "--canvas=deck", "--page", "Sidebar"}, func(a canvasArgs) string {
			if a.canvas != "deck" {
				return "--canvas= not read"
			}
			return ""
		}},
		{[]string{"show"}, func(a canvasArgs) string {
			if len(a.args) != 2 || a.args[0] != "" || a.args[1] != "" {
				return "show with nothing should still send two empty args"
			}
			return ""
		}},
		{[]string{"show", "deck", "01-page"}, func(a canvasArgs) string {
			if a.args[0] != "deck" || a.args[1] != "01-page" {
				return "show args wrong"
			}
			return ""
		}},
		{[]string{"--session", "other", "list"}, func(a canvasArgs) string {
			if a.session != "other" {
				return "--session ignored"
			}
			return ""
		}},
		{[]string{"--session=other", "where"}, func(a canvasArgs) string {
			if a.session != "other" || a.action != "where" {
				return "--session= ignored"
			}
			return ""
		}},
	}
	for _, c := range cases {
		a, err := parseCanvasArgs(c.argv, tab)
		if err != nil {
			t.Errorf("%v: %v", c.argv, err)
			continue
		}
		if msg := c.check(a); msg != "" {
			t.Errorf("%v: %s (%+v)", c.argv, msg, a)
		}
	}
}

func TestParseCanvasArgsRefusesNonsense(t *testing.T) {
	tab := env(map[string]string{"MOA_SESSION_ID": "s1"})
	cases := []struct {
		argv []string
		want string
	}{
		{[]string{"dance"}, "unknown canvas action"},
		{[]string{"new"}, "needs a TITLE"},
		{[]string{"new", "   "}, "needs a TITLE"},
		{[]string{"list", "extra"}, "takes no arguments"},
		{[]string{"show", "a", "b", "c"}, "at most"},
		{[]string{"where", "a", "b"}, "at most"},
		{[]string{"--session"}, "needs an ID"},
		{[]string{"new", "--canvas"}, "needs a name"},
		{[]string{"--wat", "list"}, "unknown flag"},
		{[]string{"new", "--wat", "T"}, "unknown flag"},
	}
	for _, c := range cases {
		_, err := parseCanvasArgs(c.argv, tab)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: err = %v, want %q", c.argv, err, c.want)
		}
	}
}

func TestParseCanvasArgsOutsideATab(t *testing.T) {
	// Run outside moa there is no session; list and new still work, and the
	// daemon decides what a missing session means.
	a, err := parseCanvasArgs([]string{"list"}, env(nil))
	if err != nil || a.session != "" {
		t.Fatalf("a = %+v, err = %v", a, err)
	}
}
