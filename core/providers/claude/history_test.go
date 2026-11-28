package claude

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moa/core/launcher"
	"moa/core/providers"
)

func TestScanTitleSkipsHugeLines(t *testing.T) {
	old := maxTitleLine
	maxTitleLine = 200 << 10 // above the reader's 64 KiB buffer, so chunks are joined
	defer func() { maxTitleLine = old }()
	path := filepath.Join(t.TempDir(), "s.jsonl")
	_ = os.WriteFile(path, []byte(`{"type":"user","message":{"role":"user","content":"`+strings.Repeat("y", 100<<10)+`"}}`+"\n"), 0o644)
	if title, _ := scanTitle(path); !strings.HasPrefix(title, "yyy") {
		t.Fatalf("a long line under the limit was not read: %q", title)
	}
	huge := `{"type":"user","message":{"role":"user","content":"` + strings.Repeat("x", maxTitleLine+10) + `"}}`
	_ = os.WriteFile(path, []byte(huge+"\n"+`{"type":"ai-title","aiTitle":"After the big line"}`+"\n"), 0o644)
	if title, empty := scanTitle(path); empty || title != "After the big line" {
		t.Fatalf("title %q empty %v", title, empty)
	}
	// Only a huge line: still listed.
	_ = os.WriteFile(path, []byte(huge+"\n"), 0o644)
	if title, empty := scanTitle(path); empty || title != "(untitled)" {
		t.Fatalf("title %q empty %v", title, empty)
	}
}

func TestTitleScanContinuesFromOffset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	_ = os.WriteFile(path, []byte(fixture), 0o644)
	first := scanTitleFrom(path, titleScan{})
	if first.offset != int64(len(fixture)) || first.custom != "My title" {
		t.Fatalf("%+v", first)
	}
	// A partial last line is read but not consumed.
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString(`{"type":"custom-title","customTitle":"Renamed"}` + "\n" + `{"type":"assist`)
	f.Close()
	next := scanTitleFrom(path, first)
	if next.custom != "Renamed" || next.firstUser != first.firstUser {
		t.Fatalf("%+v", next)
	}
	if want := int64(len(fixture) + len(`{"type":"custom-title","customTitle":"Renamed"}`+"\n")); next.offset != want {
		t.Fatalf("offset %d want %d", next.offset, want)
	}
}

func TestSessionTitleUsesCacheAndAppends(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	_ = os.WriteFile(path, []byte(fixture), 0o644)
	p := New(providers.Deps{})
	ref := providers.SessionRef{TranscriptPath: path}
	if got, _ := p.SessionTitle(context.Background(), ref); got != "My title" {
		t.Fatal(got)
	}
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString(`{"type":"custom-title","customTitle":"Second"}` + "\n")
	f.Close()
	if got, _ := p.SessionTitle(context.Background(), ref); got != "Second" {
		t.Fatal(got)
	}
	if p.history[path].scan.offset != p.history[path].size {
		t.Fatalf("%+v", p.history[path])
	}
}

func TestProjectsRootFromUserEnv(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", `C:\daemon-env`)
	p := New(providers.Deps{Env: func() launcher.Env { return launcher.NewEnv([]string{`CLAUDE_CONFIG_DIR=D:\fresh`}) }})
	if got := p.projectsRoot(); got != filepath.Join(`D:\fresh`, "projects") {
		t.Fatal(got)
	}
}

func TestTranscriptSkipsOnlyTheOddField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	lines := `{"type":"user","uuid":"u1","isMeta":"no","message":{"role":"user","content":"hello"}}
{"type":"assistant","uuid":"a1","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":42},{"type":"text","text":"kept"},"junk",{"type":"tool_use","id":"t1","name":"Read","input":{"file_path":"a.go"}}]}}
{"type":"user","uuid":"u2","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"ok","is_error":"maybe"}]}}
`
	_ = os.WriteFile(path, []byte(lines), 0o644)
	p := New(providers.Deps{})
	msgs, err := p.LoadTranscript(context.Background(), providers.SessionRef{MoaID: "m", TranscriptPath: path})
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 || msgs[0].Blocks[0].Text != "hello" {
		t.Fatalf("%+v", msgs)
	}
	a := msgs[1]
	if len(a.Blocks) != 2 || a.Blocks[0].Text != "kept" || a.Blocks[1].Tool == nil || a.Blocks[1].Tool.Status != "done" {
		t.Fatalf("%+v", a)
	}
}
