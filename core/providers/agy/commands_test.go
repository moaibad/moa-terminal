package agy

import (
	"testing"

	"moa/proto"
)

// helpFixture is `agy -p /help` as printed on 2026-11-28 (shortened), plus
// lines it might add later.
const helpFixture = "Commands:\n" +
	"/agents\tList available custom agents\n" +
	"/config (settings)\tOpen settings panel\r\n" +
	"/model\tSet a model, or run a single prompt on another model\n" +
	"/usage (quota)\tView model quota usage\n" +
	"/bad name!\tnot a command\n" +
	"/plain\n" +
	"\n" +
	"Keybindings:\n" +
	"ctrl+c\tcancel\n"

func TestParseHelp(t *testing.T) {
	got := ParseHelp(helpFixture)
	want := []proto.CommandOption{
		{Name: "agents", Description: "List available custom agents", Source: "built-in"},
		{Name: "config", Description: "Open settings panel (also /settings)", Source: "built-in"},
		{Name: "model", Description: "Set a model, or run a single prompt on another model", Source: "built-in"},
		{Name: "usage", Description: "View model quota usage (also /quota)", Source: "built-in"},
		{Name: "plain", Source: "built-in"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParseHelpUnknownOutput(t *testing.T) {
	if got := ParseHelp("Something changed\nno commands here\n"); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestMergeKeepsStaticCommands(t *testing.T) {
	got := mergeCommands(ParseHelp(helpFixture))
	names := map[string]bool{}
	for _, c := range got {
		names[c.Name] = true
	}
	for _, n := range []string{"rename", "model", "usage", "help", "clear", "agents"} {
		if !names[n] {
			t.Errorf("%s missing", n)
		}
	}
	if got[0].Name != "agents" {
		t.Errorf("parsed entries should come first: %+v", got[0])
	}
}
