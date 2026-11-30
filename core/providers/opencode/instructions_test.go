package opencode

import (
	"encoding/json"
	"strings"
	"testing"
)

func instructionsOf(t *testing.T, content string) []string {
	t.Helper()
	var cfg struct {
		Instructions []string `json:"instructions"`
	}
	if err := json.Unmarshal([]byte(content), &cfg); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, content)
	}
	return cfg.Instructions
}

func TestWithInstructionsOnEmptyContent(t *testing.T) {
	got, err := withInstructions("", "/moa/state/sessions/a/moa-instructions.md")
	if err != nil {
		t.Fatal(err)
	}
	if list := instructionsOf(t, got); len(list) != 1 || list[0] != "/moa/state/sessions/a/moa-instructions.md" {
		t.Fatalf("instructions = %v", list)
	}
}

func TestWithInstructionsKeepsTheUsersOwn(t *testing.T) {
	got, err := withInstructions(`{"instructions":["./house-style.md"],"model":"x/y"}`, "/moa/kit.md")
	if err != nil {
		t.Fatal(err)
	}
	list := instructionsOf(t, got)
	if len(list) != 2 || list[0] != "./house-style.md" || list[1] != "/moa/kit.md" {
		t.Fatalf("instructions = %v", list)
	}
	if !strings.Contains(got, `"model":"x/y"`) {
		t.Errorf("the rest of the config was dropped: %s", got)
	}
}

func TestWithInstructionsIsIdempotent(t *testing.T) {
	once, err := withInstructions("", "/moa/kit.md")
	if err != nil {
		t.Fatal(err)
	}
	twice, err := withInstructions(once, "/moa/kit.md")
	if err != nil {
		t.Fatal(err)
	}
	if list := instructionsOf(t, twice); len(list) != 1 {
		t.Fatalf("a restart added it again: %v", list)
	}
}

func TestWithInstructionsNoPath(t *testing.T) {
	got, err := withInstructions(`{"model":"x/y"}`, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != `{"model":"x/y"}` {
		t.Errorf("content changed with nothing to add: %s", got)
	}
}

func TestWithInstructionsRejectsNonObject(t *testing.T) {
	if _, err := withInstructions(`["not","an","object"]`, "/moa/kit.md"); err == nil {
		t.Error("a JSON array was accepted as the config")
	}
}
