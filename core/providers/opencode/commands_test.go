package opencode

import (
	"encoding/json"
	"testing"

	"moa/proto"
)

func TestDecodeCommands(t *testing.T) {
	var raw []json.RawMessage
	body := `[
		{"name":"init","description":"create/update AGENTS.md","source":"command","template":"x","hints":[]},
		{"name":"fix","description":"Fix it\nsecond line","source":"command","template":"y","hints":["$ARGUMENTS"],"subtask":true},
		{"name":"docs","source":"mcp","template":"z","hints":[]},
		{"name":"brainstorm","source":"skill","extra":{"new":1},"hints":[]},
		{"name":"","source":"command"},
		{"name":42},
		"not an object"
	]`
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		t.Fatal(err)
	}
	got := decodeCommands(raw, map[string]bool{"init": true})
	want := []proto.CommandOption{
		{Name: "init", Description: "create/update AGENTS.md", Source: "built-in"},
		{Name: "fix", Description: "Fix it", Source: "custom"},
		{Name: "docs", Source: "mcp"},
		{Name: "brainstorm", Source: "skill"},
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
