package claude

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moa/core/providers"
)

const fixture = `{"type":"custom-title","customTitle":"Judul saya","sessionId":"s1"}
{"type":"user","uuid":"u1","timestamp":"2026-11-28T00:00:00Z","message":{"role":"user","content":"perbaiki bug <system-reminder>abaikan</system-reminder>"}}
{"type":"user","uuid":"u0","isMeta":true,"message":{"role":"user","content":"meta"}}
{"type":"assistant","uuid":"a1","message":{"id":"msg1","role":"assistant","content":[{"type":"thinking","thinking":"hmm"}]}}
{"type":"assistant","uuid":"a2","message":{"id":"msg1","role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Edit","input":{"file_path":"a.go","old_string":"x","new_string":"y"}}]}}
{"type":"user","uuid":"u2","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}
{"type":"assistant","uuid":"a3","message":{"id":"msg2","role":"assistant","content":[{"type":"text","text":"Selesai."}]}}
{"type":"weird-new-type","foo":1}
{"type":"assistant","uuid":"a4","isSidechain":true,"message":{"id":"msg3","role":"assistant","content":[{"type":"text","text":"subagent"}]}}
`

func TestTranscriptParse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "s1.jsonl")
	// write in two halves to exercise the partial-line handling
	half := len(fixture) / 2
	_ = os.WriteFile(path, []byte(fixture[:half]), 0o644)
	p := New(providers.Deps{})
	ref := providers.SessionRef{MoaID: "m", TranscriptPath: path}
	if _, err := p.LoadTranscript(context.Background(), ref); err != nil {
		t.Fatal(err)
	}
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString(fixture[half:])
	f.Close()
	msgs, err := p.LoadTranscript(context.Background(), ref)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 3 {
		b, _ := json.MarshalIndent(msgs, "", " ")
		t.Fatalf("want 3 messages, got %d: %s", len(msgs), b)
	}
	if msgs[0].Role != "user" || msgs[0].Blocks[0].Text != "perbaiki bug" {
		t.Fatalf("user: %+v", msgs[0])
	}
	a := msgs[1]
	if len(a.Blocks) != 2 || a.Blocks[0].Kind != "thinking" || a.Blocks[1].Tool == nil {
		t.Fatalf("assistant: %+v", a)
	}
	tool := a.Blocks[1].Tool
	if tool.Status != "done" || tool.Output != "ok" || tool.Diff == nil || tool.Title != "Mengedit a.go" {
		t.Fatalf("tool: %+v", tool)
	}
	if msgs[2].Blocks[0].Text != "Selesai." {
		t.Fatalf("last: %+v", msgs[2])
	}
}

func TestScanTitlePrefersCustom(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	_ = os.WriteFile(path, []byte(fixture), 0o644)
	title, empty := scanTitle(path)
	if empty || title != "Judul saya" {
		t.Fatalf("title %q empty %v", title, empty)
	}
}

func TestEncodeProjectDir(t *testing.T) {
	if got := encodeProjectDir(`D:\Code\moa`); got != "D--Code-moa" {
		t.Fatal(got)
	}
}

func TestStatuslineUsage(t *testing.T) {
	p := New(providers.Deps{})
	ws, ok := p.UsageFromStatusline([]byte(`{"rate_limits":{"five_hour":{"used_percentage":16,"resets_at":1795854000},"seven_day":{"used_percentage":15,"resets_at":1796349600}}}`))
	if !ok || len(ws) != 2 || ws[0].Pct != 16 || ws[0].Kind != "used" || ws[0].ResetsAt == "" {
		t.Fatalf("%+v", ws)
	}
	if _, ok := p.UsageFromStatusline([]byte(`{"model":{}}`)); ok {
		t.Fatal("no rate limits should be !ok")
	}
}

func TestSettingsMerge(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.json")
	_ = os.WriteFile(base, []byte(`{"model":"opus","hooks":{"Stop":[{"hooks":[{"type":"command","command":"mine"}]}]}}`), 0o644)
	out, err := writeSettings(base, dir, `C:\Users\me\.moa\bin\moa_daemon.exe`)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	s := string(b)
	for _, want := range []string{`"model": "opus"`, `"command": "mine"`, `C:/Users/me/.moa/bin/moa_daemon.exe hook`, `moa_daemon.exe statusline`, `SessionStart`} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in %s", want, s)
		}
	}
}
