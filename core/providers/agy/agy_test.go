package agy

import (
	"encoding/json"
	"testing"
)

func TestParseUsage(t *testing.T) {
	out := "Gemini Models\tWeekly Limit Remaining\t27%\t2026-12-03T07:27:19Z\r\n" +
		"Gemini Models\tFive Hour Limit Remaining\t99%\t2026-11-28T11:13:08Z\n" +
		"Claude and GPT models\tFive Hour Limit Remaining\tdisabled\t\n" +
		"noise line\n"
	ws := ParseUsage(out)
	if len(ws) != 3 {
		t.Fatalf("%+v", ws)
	}
	if ws[0].Name != "Weekly" || ws[0].Pct != 27 || ws[0].Kind != "remaining" || ws[0].ResetsAt == "" {
		t.Fatalf("%+v", ws[0])
	}
	if !ws[2].Disabled || ws[2].Name != "5 hours" {
		t.Fatalf("%+v", ws[2])
	}
}

func TestBuildMessages(t *testing.T) {
	raw := []string{
		`{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"Hello "}}`,
		`{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"agy"}}`,
		`{"sessionUpdate":"agent_thought_chunk","content":{"type":"text","text":"thinking"}}`,
		`{"sessionUpdate":"tool_call","toolCallId":"t1","title":"Read a.go","kind":"read","status":"pending"}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"t1","status":"completed","content":[{"type":"content","content":{"type":"text","text":"contents"}}]}`,
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"ok"}}`,
		`{"sessionUpdate":"usage_update","used":1}`,
	}
	var ups []json.RawMessage
	for _, r := range raw {
		ups = append(ups, json.RawMessage(r))
	}
	msgs := buildMessages(ups)
	if len(msgs) != 2 || msgs[0].Blocks[0].Text != "Hello agy" {
		t.Fatalf("%+v", msgs)
	}
	a := msgs[1]
	if len(a.Blocks) != 3 || a.Blocks[0].Kind != "thinking" || a.Blocks[1].Tool.Status != "done" || a.Blocks[1].Tool.Output != "contents" || a.Blocks[2].Text != "ok" {
		t.Fatalf("%+v", a)
	}
}

func TestNormDir(t *testing.T) {
	if normDir("/C:/Users/acerf") != normDir(`c:\users\acerf\`) {
		t.Fatal("normDir mismatch")
	}
	if normDir("file:///d%3A/Code/x") != normDir(`D:\Code\x`) {
		t.Fatal("file uri mismatch")
	}
}
