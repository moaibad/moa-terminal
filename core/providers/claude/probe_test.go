package claude

import "testing"

func TestParseInitReadsClaudesCommands(t *testing.T) {
	line := []byte(`{"type":"system","subtype":"init","new_field":{"x":1},"slash_commands":["clear","code-review","__remote-workflow","anthropic-skills:pdf","my-plugin:deploy","bad name"],"terminal_slash_commands":["doctor"],"skills":["code-review","anthropic-skills:pdf"]}`)
	list, ok := ParseInit(line)
	if !ok {
		t.Fatal("init record not read")
	}
	want := map[string]string{"clear": "built-in", "code-review": "skill", "anthropic-skills:pdf": "skill", "my-plugin:deploy": "plugin", "doctor": "built-in"}
	if len(list) != len(want) {
		t.Fatalf("got %+v", list)
	}
	for _, c := range list {
		if want[c.Name] != c.Source {
			t.Fatalf("%s: source %q", c.Name, c.Source)
		}
	}
}

func TestParseInitIgnoresOtherRecords(t *testing.T) {
	for _, l := range []string{`{"type":"assistant","message":{}}`, `{"type":"system","subtype":"thinking_tokens"}`, `not json`, ``} {
		if _, ok := ParseInit([]byte(l)); ok {
			t.Fatalf("read %q as init", l)
		}
	}
}
