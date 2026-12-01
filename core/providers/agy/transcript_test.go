package agy

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"moa/core/providers"
)

func updates(lines ...string) []json.RawMessage {
	var ups []json.RawMessage
	for _, l := range lines {
		ups = append(ups, json.RawMessage(l))
	}
	return ups
}

func TestPlanIsOneBlockThatUpdates(t *testing.T) {
	msgs := buildMessages(updates(
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Looked around, done."}}`,
		`{"sessionUpdate":"plan","entries":[{"content":"Read the code","status":"in_progress"},{"content":"Fix it","status":"pending"}]}`,
		`{"sessionUpdate":"plan","entries":[{"content":"Read the code","status":"completed"},{"content":"Fix it","status":"in_progress"}],"future":true}`,
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Fixing now."}}`,
	))
	if len(msgs) != 1 {
		t.Fatalf("%+v", msgs)
	}
	b := msgs[0].Blocks
	if len(b) != 3 || b[0].Text != "Looked around, done." || b[1].Kind != "todos" || b[2].Text != "Fixing now." {
		t.Fatalf("blocks: %+v", b)
	}
	if len(b[1].Todos) != 2 || b[1].Todos[0].Status != "completed" || b[1].Todos[1].Text != "Fix it" {
		t.Fatalf("plan: %+v", b[1].Todos)
	}
}

func TestDiffContentBecomesHunks(t *testing.T) {
	old := "package a\n\nfunc a() {}\n\nfunc b() {\n\treturn\n}\n\nfunc c() {}\n"
	neu := "package a\n\nfunc a() {}\n\nfunc b() {\n\tprintln()\n\treturn\n}\n\nfunc c() {}\n"
	content, _ := json.Marshal([]map[string]string{{"type": "diff", "path": "a.go", "oldText": old, "newText": neu}})
	msgs := buildMessages(updates(
		`{"sessionUpdate":"tool_call","toolCallId":"t1","title":"Edit a.go","kind":"edit","status":"pending"}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"t1","status":"completed","content":`+string(content)+`}`,
	))
	d := msgs[0].Blocks[0].Tool.Diff
	if d == nil || len(d.Hunks) != 1 || d.Old != "" {
		t.Fatalf("diff: %+v", d)
	}
	h := d.Hunks[0]
	want := []string{" ", " func b() {", "+\tprintln()", " \treturn", " }"}
	if h.OldStart != 4 || h.NewStart != 4 || strings.Join(h.Lines, "|") != strings.Join(want, "|") {
		t.Fatalf("hunk: %+v", h)
	}
}

func TestLineHunksSeparatesDistantChanges(t *testing.T) {
	var a, b []string
	for i := 0; i < 30; i++ {
		a = append(a, fmt.Sprint("line ", i))
		b = append(b, fmt.Sprint("line ", i))
	}
	b[2], b[25] = "changed", "changed"
	hunks, cut := lineHunks(strings.Join(a, "\n"), strings.Join(b, "\n"))
	if cut || len(hunks) != 2 || hunks[0].OldStart != 1 || len(hunks[0].Lines) != 6 || hunks[1].OldStart != 24 || hunks[1].Lines[2] != "-line 25" || len(hunks[1].Lines) != 6 {
		t.Fatalf("%+v", hunks)
	}
	// A new file: everything added, numbered from 1.
	hunks, _ = lineHunks("", "a\nb\n")
	if len(hunks) != 1 || hunks[0].NewStart != 1 || strings.Join(hunks[0].Lines, "|") != "+a|+b" {
		t.Fatalf("new file: %+v", hunks)
	}
}

func TestForgetWinsOverALateLoad(t *testing.T) {
	p := New(providers.Deps{})
	ref := providers.SessionRef{MoaID: "m", AgentSessionID: "c1"}
	p.keepLoaded(ref, nil)
	if p.loaded["m"].agentID != "c1" {
		t.Fatal("load not kept")
	}
	p.Forget("m")
	p.keepLoaded(ref, nil) // a load that started before the tab closed
	if p.loaded["m"].agentID != "" {
		t.Fatal("forgotten state came back")
	}
}

func TestAnUnansweredQuestionIsNotAFailure(t *testing.T) {
	msgs := buildMessages(updates(
		`{"sessionUpdate":"tool_call","toolCallId":"q1","kind":"other","title":"Run ask_question","status":"failed"}`,
		`{"sessionUpdate":"tool_call","toolCallId":"c1","kind":"execute","title":"Run go test","status":"failed","content":[{"type":"content","content":{"type":"text","text":"exit 1"}}]}`,
		`{"sessionUpdate":"tool_call","toolCallId":"q2","kind":"other","title":"Run ask_question","status":"completed"}`,
	))
	b := msgs[0].Blocks
	if len(b) != 3 {
		t.Fatalf("blocks: %+v", b)
	}
	if b[0].Tool.Status != "done" || b[0].Tool.Note != "not answered" {
		t.Fatalf("unanswered question: %+v", b[0].Tool)
	}
	// A call that failed with a reason of its own is still a failure.
	if b[1].Tool.Status != "error" || b[1].Tool.Note != "" {
		t.Fatalf("failed command: %+v", b[1].Tool)
	}
	if b[2].Tool.Status != "done" || b[2].Tool.Note != "" {
		t.Fatalf("answered question: %+v", b[2].Tool)
	}
}

func TestALateResultClearsTheUnansweredNote(t *testing.T) {
	msgs := buildMessages(updates(
		`{"sessionUpdate":"tool_call","toolCallId":"q1","kind":"other","title":"Run ask_question","status":"failed"}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"q1","status":"completed","content":[{"type":"content","content":{"type":"text","text":"Durian"}}]}`,
	))
	tool := msgs[0].Blocks[0].Tool
	if tool.Status != "done" || tool.Note != "" || tool.Output != "Durian" {
		t.Fatalf("%+v", tool)
	}
}
