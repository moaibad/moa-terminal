package opencode

import (
	"encoding/json"
	"strings"
	"testing"
)

func decodeAll(t *testing.T, lines ...string) []apiMessage {
	t.Helper()
	var raw []json.RawMessage
	for _, l := range lines {
		raw = append(raw, json.RawMessage(l))
	}
	return decodeMessages(raw)
}

func TestErrorsAndAbortsAreNotices(t *testing.T) {
	msgs := buildMessages(decodeAll(t,
		`{"info":{"id":"m1","role":"user"},"parts":[{"type":"text","text":"go"}]}`,
		`{"info":{"id":"m2","role":"assistant","error":{"name":"APIError","data":{"message":"Rate limited","statusCode":429}}},"parts":[{"type":"text","text":"Start"}]}`,
		`{"info":{"id":"m3","role":"assistant","error":{"name":"MessageAbortedError","data":{}}},"parts":[]}`,
		`{"info":{"id":"m4","role":"assistant","error":"something odd"},"parts":[]}`,
		`{"info":{"id":"m5","role":"assistant","error":{"name":"ProviderAuthError","data":{"providerID":"x","message":"Bad key"}}},"parts":[]}`,
	))
	if len(msgs) != 5 {
		t.Fatalf("%+v", msgs)
	}
	if b := msgs[1].Blocks; len(b) != 2 || b[1].Kind != "notice" || b[1].Level != "error" || b[1].Text != "API: Rate limited" {
		t.Fatalf("api error: %+v", b)
	}
	if b := msgs[2].Blocks; len(b) != 1 || b[0].Text != "Interrupted" || b[0].Level != "faint" {
		t.Fatalf("abort: %+v", b)
	}
	if b := msgs[3].Blocks; len(b) != 1 || b[0].Level != "error" {
		t.Fatalf("unknown shape: %+v", b)
	}
	if b := msgs[4].Blocks; b[0].Text != "ProviderAuth: Bad key" {
		t.Fatalf("auth: %+v", b)
	}
}

func TestStatsAndEditDiff(t *testing.T) {
	diff := "Index: a.go\n===\n--- a.go\n+++ a.go\n@@ -3,3 +3,4 @@\n func a() {\n-\treturn\n+\tprintln()\n+\treturn\n }\n\\ No newline at end of file\n"
	meta, _ := json.Marshal(map[string]any{"diff": diff, "future": 1})
	msgs := buildMessages(decodeAll(t,
		`{"info":{"id":"m1","role":"assistant","time":{"created":1000,"completed":135000},"cost":0.0123,"tokens":{"input":900,"output":300,"reasoning":20,"cache":{"read":5}}},"parts":[`+
			`{"type":"tool","tool":"edit","callID":"c1","state":{"status":"completed","input":{"filePath":"a.go","oldString":"x","newString":"y"},"metadata":`+string(meta)+`}},`+
			`{"type":"tool","tool":"edit","callID":"c2","state":{"status":"running","input":{"filePath":"b.go","oldString":"x","newString":"y"},"metadata":"odd"}}]}`,
	))
	s := msgs[0].Stats
	if s == nil || s.DurationMs != 134000 || s.OutputTokens != 320 || s.Cost != 0.0123 {
		t.Fatalf("stats: %+v", s)
	}
	d := msgs[0].Blocks[0].Tool.Diff
	if d == nil || len(d.Hunks) != 1 || d.Hunks[0].OldStart != 3 || d.Hunks[0].NewStart != 3 || strings.Join(d.Hunks[0].Lines, "|") != " func a() {|-\treturn|+\tprintln()|+\treturn| }" {
		t.Fatalf("diff: %+v", d)
	}
	if d := msgs[0].Blocks[1].Tool.Diff; d == nil || d.Old != "x" || len(d.Hunks) != 0 {
		t.Fatalf("fallback: %+v", d)
	}
}
