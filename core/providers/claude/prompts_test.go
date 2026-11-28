package claude

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moa/core/providers"
	"moa/proto"
)

const askHook = `{"hook_event_name":"PreToolUse","tool_name":"AskUserQuestion","tool_use_id":"toolu_1","tool_input":{"questions":[{"question":"Pick one","options":[{"label":"A"},{"label":"B"}]}]}}`

func pendingAfter(t *testing.T, p *Provider, payload string) []proto.Prompt {
	t.Helper()
	if _, ok := p.PromptsFromHook("m", []byte(askHook)); !ok {
		t.Fatal("question not recognised")
	}
	p.PromptsFromHook("m", []byte(payload))
	got, _ := p.LoadPrompts(context.Background(), providers.SessionRef{MoaID: "m"})
	return got
}

func TestQuestionClearedWithoutPostToolUse(t *testing.T) {
	p := New(providers.Deps{})
	if got := pendingAfter(t, p, `{"hook_event_name":"PostToolUseFailure","tool_name":"AskUserQuestion","tool_use_id":"toolu_1"}`); len(got) != 0 {
		t.Fatalf("failure kept %+v", got)
	}
	if got := pendingAfter(t, p, `{"hook_event_name":"Notification","notification_type":"idle_prompt","message":"Claude is waiting for your input"}`); len(got) != 0 {
		t.Fatalf("idle prompt kept %+v", got)
	}
	if got := pendingAfter(t, p, `{"hook_event_name":"Notification","notification_type":"permission_prompt"}`); len(got) != 1 {
		t.Fatalf("permission notification cleared the question: %+v", got)
	}
}

func TestQuestionClearedByTranscriptResult(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	_ = os.WriteFile(path, []byte(`{"type":"assistant","uuid":"a1","message":{"id":"m1","role":"assistant","content":[{"type":"tool_use","id":"toolu_1","name":"AskUserQuestion","input":{}}]}}
{"type":"user","uuid":"u1","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"rejected","is_error":true}]}}
`), 0o644)
	p := New(providers.Deps{})
	p.PromptsFromHook("m", []byte(askHook))
	ref := providers.SessionRef{MoaID: "m", TranscriptPath: path}
	if _, err := p.LoadTranscript(context.Background(), ref); err != nil {
		t.Fatal(err)
	}
	if got, _ := p.LoadPrompts(context.Background(), ref); len(got) != 0 {
		t.Fatalf("answered question still pending: %+v", got)
	}
}

func TestTypedAnswerIsOneLine(t *testing.T) {
	p := New(providers.Deps{})
	pr := proto.Prompt{Options: []proto.PromptOption{{ID: "1"}, {ID: "2"}}}
	steps, err := p.AnswerPrompt(context.Background(), providers.SessionRef{}, pr, proto.PromptAnswer{Text: "line one\r\nline two\x1b[A\x03"})
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 3 || string(steps[0]) != "3" || string(steps[2]) != "\r" {
		t.Fatalf("%q", steps)
	}
	if s := string(steps[1]); strings.ContainsAny(s, "\r\n\x1b\x03") || !strings.HasPrefix(s, "line one") {
		t.Fatalf("%q", s)
	}
	if _, err := p.AnswerPrompt(context.Background(), providers.SessionRef{}, pr, proto.PromptAnswer{Text: "\r\n"}); err == nil {
		t.Fatal("control-only answer accepted")
	}
}

func TestSettingsRefuseMalformedBase(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "settings.json")
	_ = os.WriteFile(base, []byte(`{"permissions":{"deny":["Bash(rm:*)"]},`), 0o644)
	if _, err := writeSettings(base, dir, "moa_daemon.exe", nil); err == nil {
		t.Fatal("malformed settings accepted")
	}
	if _, err := writeSettings(filepath.Join(dir, "missing.json"), dir, "moa_daemon.exe", nil); err != nil {
		t.Fatalf("missing settings must be fine: %v", err)
	}
}
