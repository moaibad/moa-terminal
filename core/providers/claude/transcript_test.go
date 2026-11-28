package claude

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moa/core/providers"
	"moa/proto"
)

func loadFixture(t *testing.T, lines ...string) (*Provider, providers.SessionRef, []proto.Message) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := New(providers.Deps{})
	ref := providers.SessionRef{MoaID: "m", TranscriptPath: path}
	msgs, err := p.LoadTranscript(context.Background(), ref)
	if err != nil {
		t.Fatal(err)
	}
	return p, ref, msgs
}

func dump(msgs []proto.Message) string {
	b, _ := json.MarshalIndent(msgs, "", " ")
	return string(b)
}

func TestQueuedPromptIsAUserMessage(t *testing.T) {
	_, _, msgs := loadFixture(t,
		`{"type":"user","uuid":"u1","parentUuid":null,"message":{"role":"user","content":"start the build"}}`,
		`{"type":"assistant","uuid":"a1","parentUuid":"u1","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":"Building."}]}}`,
		`{"type":"attachment","uuid":"q1","parentUuid":"a1","timestamp":"2026-11-28T00:00:01Z","attachment":{"type":"queued_command","commandMode":"prompt","prompt":"also run the tests","origin":{"kind":"human"}}}`,
		`{"type":"attachment","uuid":"q2","parentUuid":"q1","attachment":{"type":"queued_command","commandMode":"prompt","prompt":"[Subagent hand-back] report","origin":{"kind":"peer"}}}`,
		`{"type":"attachment","uuid":"q3","parentUuid":"q2","attachment":{"type":"queued_command","commandMode":"task-notification","prompt":"<task-notification/>"}}`,
		`{"type":"attachment","uuid":"q4","parentUuid":"q3","attachment":{"type":"queued_command","commandMode":"prompt","prompt":42}}`,
		`{"type":"attachment","uuid":"q5","parentUuid":"q4","attachment":{"type":"queued_command","commandMode":"prompt","prompt":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"iVBORw0KGgo="}},{"type":"text","text":"look at this"}]}}`,
		`{"type":"attachment","uuid":"x1","parentUuid":"q5","attachment":{"type":"deferred_tools_record","tools":[]}}`,
		// The CLI may also write the queued prompt as a user message.
		`{"type":"user","uuid":"u2","parentUuid":"x1","message":{"role":"user","content":"also run the tests"}}`,
	)
	if len(msgs) != 4 {
		t.Fatalf("want 4 messages: %s", dump(msgs))
	}
	if msgs[2].ID != "q1" || msgs[2].Role != "user" || msgs[2].Blocks[0].Text != "also run the tests" || msgs[2].Time == "" {
		t.Fatalf("queued prompt: %+v", msgs[2])
	}
	q := msgs[3]
	if q.ID != "q5" || q.Blocks[0].Text != "look at this" || q.Blocks[1].Kind != "image" || q.Blocks[1].Image.ID != "q5/0" {
		t.Fatalf("queued prompt with image: %s", dump(msgs[3:]))
	}
}

func TestCompactionIsANotice(t *testing.T) {
	_, _, msgs := loadFixture(t,
		`{"type":"user","uuid":"u1","parentUuid":null,"message":{"role":"user","content":"first question"}}`,
		`{"type":"assistant","uuid":"a1","parentUuid":"u1","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":"First answer."}]}}`,
		// The boundary has no parent; its logical parent may live in another file.
		`{"type":"system","subtype":"compact_boundary","uuid":"c1","parentUuid":null,"logicalParentUuid":"elsewhere","content":"Conversation compacted"}`,
		`{"type":"user","uuid":"s1","parentUuid":"c1","isCompactSummary":true,"isVisibleInTranscriptOnly":true,"message":{"role":"user","content":"This session is being continued from a previous conversation. Summary: things happened."}}`,
		`{"type":"user","uuid":"u2","parentUuid":"s1","message":{"role":"user","content":"next question"}}`,
	)
	if len(msgs) != 4 {
		t.Fatalf("want 4 messages (earlier ones stay): %s", dump(msgs))
	}
	n := msgs[2]
	if n.Role != "system" || n.Blocks[0].Kind != "notice" || n.Blocks[0].Text != "Conversation compacted" || !strings.Contains(n.Blocks[0].Detail, "Summary: things happened") {
		t.Fatalf("notice: %s", dump(msgs[2:3]))
	}
}

func TestInterruptIsANotice(t *testing.T) {
	_, _, msgs := loadFixture(t,
		`{"type":"user","uuid":"u1","message":{"role":"user","content":"do it"}}`,
		`{"type":"assistant","uuid":"a1","message":{"id":"m1","role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"sleep 100","description":"Wait a while"}}]}}`,
		`{"type":"user","uuid":"r1","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","is_error":true,"content":"The user doesn't want to proceed."},{"type":"text","text":"[Request interrupted by user for tool use]"}]}}`,
		`{"type":"user","uuid":"r2","message":{"role":"user","content":[{"type":"text","text":"[Request interrupted by user]"}]}}`,
	)
	if len(msgs) != 4 {
		t.Fatalf("want 4: %s", dump(msgs))
	}
	for _, m := range msgs[2:] {
		if m.Role != "system" || m.Blocks[0].Text != "Interrupted" || m.Blocks[0].Level != "faint" {
			t.Fatalf("interrupt: %s", dump(msgs))
		}
	}
	tool := msgs[1].Blocks[0].Tool
	if tool.Status != "error" || tool.Title != "Wait a while" || tool.Input != "sleep 100" {
		t.Fatalf("tool: %+v", tool)
	}
}

func TestRewindShowsOnlyTheActiveBranch(t *testing.T) {
	_, _, msgs := loadFixture(t,
		`{"type":"user","uuid":"u1","parentUuid":null,"message":{"role":"user","content":"question one"}}`,
		`{"type":"assistant","uuid":"a1","parentUuid":"u1","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":"Answer one."}]}}`,
		`{"type":"user","uuid":"u2","parentUuid":"a1","message":{"role":"user","content":"question two"}}`,
		`{"type":"assistant","uuid":"a2","parentUuid":"u2","message":{"id":"m2","role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Read","input":{"file_path":"a.go"}}]}}`,
		`{"type":"assistant","uuid":"a2b","parentUuid":"a2","message":{"id":"m2","role":"assistant","content":[{"type":"tool_use","id":"t2","name":"Read","input":{"file_path":"b.go"}}]}}`,
		// Parallel tool results branch off the record of their own call.
		`{"type":"user","uuid":"r1","parentUuid":"a2","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"x"}]}}`,
		`{"type":"user","uuid":"r2","parentUuid":"r1","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t2","content":"y"}]}}`,
		`{"type":"assistant","uuid":"a3","parentUuid":"r2","message":{"id":"m3","role":"assistant","content":[{"type":"text","text":"Answer two."}]}}`,
		// Rewound to after answer one, asked again.
		`{"type":"user","uuid":"u3","parentUuid":"a1","message":{"role":"user","content":"question two, rephrased"}}`,
		`{"type":"assistant","uuid":"a4","parentUuid":"u3","message":{"id":"m4","role":"assistant","content":[{"type":"text","text":"Better answer."}]}}`,
	)
	var got []string
	for _, m := range msgs {
		got = append(got, m.ID)
	}
	if strings.Join(got, ",") != "u1,m1,u3,m4" {
		t.Fatalf("visible: %v", got)
	}
}

func TestBranchSwitchRepublishes(t *testing.T) {
	p, ref, msgs := loadFixture(t,
		`{"type":"user","uuid":"u1","parentUuid":null,"message":{"role":"user","content":"one"}}`,
		`{"type":"assistant","uuid":"a1","parentUuid":"u1","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":"A."}]}}`,
		`{"type":"user","uuid":"u2","parentUuid":"a1","message":{"role":"user","content":"two"}}`,
	)
	if len(msgs) != 3 {
		t.Fatalf("before: %s", dump(msgs))
	}
	f, _ := os.OpenFile(ref.TranscriptPath, os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString(`{"type":"system","subtype":"informational","uuid":"x1","parentUuid":"a1"}` + "\n")
	f.Close()
	msgs, _ = p.LoadTranscript(context.Background(), ref)
	if len(msgs) != 2 {
		t.Fatalf("a branch from a1 hides u2: %s", dump(msgs))
	}
}

func TestForgetWinsOverARunningLoad(t *testing.T) {
	p, ref, _ := loadFixture(t, `{"type":"user","uuid":"u1","message":{"role":"user","content":"hi"}}`)
	p.Forget(ref.MoaID)
	msgs, err := p.LoadTranscript(context.Background(), ref)
	if err != nil || msgs != nil {
		t.Fatalf("load after forget: %v %v", msgs, err)
	}
	p.mu.Lock()
	st := p.transcripts[ref.MoaID]
	p.mu.Unlock()
	if st != nil {
		t.Fatal("forgotten state came back")
	}
	if _, err := p.LoadPrompts(context.Background(), ref); err != nil {
		t.Fatal(err)
	}
}

func TestEditResultCarriesItsPatch(t *testing.T) {
	_, _, msgs := loadFixture(t,
		`{"type":"assistant","uuid":"a1","message":{"id":"m1","role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Edit","input":{"file_path":"a.go","old_string":"x := 1","new_string":"x := 2"}},{"type":"tool_use","id":"t2","name":"MultiEdit","input":{"file_path":"b.go","edits":[{"old_string":"a","new_string":"b"},{"old_string":"c\nd","new_string":"e"}]}}]}}`,
		`{"type":"user","uuid":"r1","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]},"toolUseResult":{"filePath":"a.go","oldString":"x := 1","newString":"x := 2","structuredPatch":[{"oldStart":10,"oldLines":3,"newStart":10,"newLines":3,"lines":[" func f() {","-\tx := 1","+\tx := 2"," }"]}],"futureField":{"a":1}}}`,
		`{"type":"user","uuid":"r2","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t2","content":"ok"}]},"toolUseResult":"Error: odd shape"}`,
	)
	edit := msgs[0].Blocks[0].Tool
	if edit.Diff == nil || len(edit.Diff.Hunks) != 1 || edit.Diff.Hunks[0].OldStart != 10 || edit.Diff.Hunks[0].Lines[1] != "-\tx := 1" || edit.Diff.Old != "" {
		t.Fatalf("edit diff: %+v", edit.Diff)
	}
	multi := msgs[0].Blocks[1].Tool
	if multi.Diff == nil || len(multi.Diff.Hunks) != 2 || strings.Join(multi.Diff.Hunks[1].Lines, "|") != "-c|-d|+e" || multi.Diff.Hunks[1].OldStart != 0 {
		t.Fatalf("multiedit diff: %+v", multi.Diff)
	}
}

func TestSpecialTools(t *testing.T) {
	_, _, msgs := loadFixture(t,
		`{"type":"assistant","uuid":"a1","message":{"id":"m1","role":"assistant","content":[`+
			`{"type":"tool_use","id":"t1","name":"ExitPlanMode","input":{"plan":"# Plan\n1. Do it"}},`+
			`{"type":"tool_use","id":"t2","name":"TodoWrite","input":{"todos":[{"content":"Write tests","status":"completed","activeForm":"Writing"},{"content":"Ship","status":"pending"}]}},`+
			`{"type":"tool_use","id":"t3","name":"Agent","input":{"description":"Look around","prompt":"..."}},`+
			`{"type":"tool_use","id":"t4","name":"mcp__Claude_Browser__browser_batch","input":{}},`+
			`{"type":"tool_use","id":"t5","name":"mcp__8006b7f6-bd14-44ab-bcb1-4b486329de6f__execute_sql","input":{}}]}}`,
		`{"type":"user","uuid":"r1","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t3","content":[{"type":"text","text":"## Findings\n- one"}]}]}}`,
	)
	b := msgs[0].Blocks
	if b[0].Tool.Plan != "# Plan\n1. Do it" || b[0].Tool.Input != "" {
		t.Fatalf("plan: %+v", b[0].Tool)
	}
	if len(b[1].Tool.Todos) != 2 || b[1].Tool.Todos[0].Status != "completed" || b[1].Tool.Todos[1].Text != "Ship" {
		t.Fatalf("todos: %+v", b[1].Tool)
	}
	if b[2].Tool.Format != "markdown" || b[2].Tool.Output != "## Findings\n- one" {
		t.Fatalf("agent: %+v", b[2].Tool)
	}
	if b[3].Tool.Title != "Claude Browser · browser batch" || b[4].Tool.Title != "execute sql" {
		t.Fatalf("mcp titles: %q %q", b[3].Tool.Title, b[4].Tool.Title)
	}
}

func TestImagesAreRefsLoadedOnDemand(t *testing.T) {
	p, ref, msgs := loadFixture(t,
		`{"type":"user","uuid":"u1","message":{"role":"user","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"AAAA"}},{"type":"text","text":"what is this"}]}}`,
		`{"type":"assistant","uuid":"a1","message":{"id":"m1","role":"assistant","content":[{"type":"tool_use","id":"t1","name":"mcp__Claude_Browser__computer","input":{"action":"screenshot"}}]}}`,
		`{"type":"user","uuid":"r1","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"Took a screenshot"},{"type":"image","source":{"type":"base64","media_type":"image/jpeg","data":"/9j/BBBB"}},{"type":"image","source":{"type":"base64","media_type":"image/svg+xml","data":"PHN2Zz4="}}]}]}}`,
	)
	u := msgs[0]
	if u.Blocks[0].Text != "what is this" || u.Blocks[1].Image == nil || u.Blocks[1].Image.ID != "u1/0" {
		t.Fatalf("user: %s", dump(msgs[:1]))
	}
	tool := msgs[1].Blocks[0].Tool
	if tool.Output != "Took a screenshot" || len(tool.Images) != 1 || tool.Images[0].Mime != "image/jpeg" {
		t.Fatalf("tool: %+v", tool)
	}
	if strings.Contains(dump(msgs), "BBBB") {
		t.Fatal("image data inlined in the snapshot")
	}
	mime, data, err := p.LoadImage(context.Background(), ref, tool.Images[0].ID)
	if err != nil || mime != "image/jpeg" || data != "/9j/BBBB" {
		t.Fatalf("load: %q %q %v", mime, data, err)
	}
	if _, data, _ := p.LoadImage(context.Background(), ref, "u1/0"); data != "AAAA" {
		t.Fatalf("user image: %q", data)
	}
	if _, _, err := p.LoadImage(context.Background(), ref, "nope/0"); err == nil {
		t.Fatal("unknown id loaded")
	}
}

func TestTurnStats(t *testing.T) {
	_, _, msgs := loadFixture(t,
		`{"type":"user","uuid":"u1","message":{"role":"user","content":"go"}}`,
		`{"type":"assistant","uuid":"a1","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":"Step."}],"usage":{"input_tokens":4,"output_tokens":100}}}`,
		`{"type":"assistant","uuid":"a2","message":{"id":"m1","role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Read","input":{"file_path":"a.go"}}],"usage":{"output_tokens":250}}}`,
		`{"type":"assistant","uuid":"a3","message":{"id":"m2","role":"assistant","content":[{"type":"text","text":"Done."}],"usage":{"output_tokens":"odd"}}}`,
		`{"type":"system","subtype":"turn_duration","uuid":"d1","durationMs":134000,"messageCount":4}`,
	)
	if s := msgs[1].Stats; s == nil || s.OutputTokens != 250 {
		t.Fatalf("m1 stats: %+v", s)
	}
	if s := msgs[2].Stats; s == nil || s.DurationMs != 134000 || msgs[2].Blocks[0].Text != "Done." {
		t.Fatalf("m2 stats: %s", dump(msgs))
	}
}

func TestShellModeAndHiddenThinking(t *testing.T) {
	_, _, msgs := loadFixture(t,
		`{"type":"user","uuid":"u1","message":{"role":"user","content":"<bash-input>git status</bash-input>"}}`,
		`{"type":"user","uuid":"u2","message":{"role":"user","content":"<bash-stdout>On branch main\n</bash-stdout><bash-stderr></bash-stderr>"}}`,
		`{"type":"assistant","uuid":"a1","message":{"id":"m1","role":"assistant","content":[{"type":"thinking","thinking":"","signature":"sig"}]}}`,
		`{"type":"assistant","uuid":"a2","message":{"id":"m1","role":"assistant","content":[{"type":"redacted_thinking","data":"xyz"}]}}`,
		`{"type":"assistant","uuid":"a3","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":"Clean tree."}]}}`,
		`{"type":"assistant","uuid":"a4","message":{"id":"m2","role":"assistant","content":[{"type":"text","text":"  "}]}}`,
	)
	if len(msgs) != 2 {
		t.Fatalf("want shell + reply (blank reply skipped): %s", dump(msgs))
	}
	sh := msgs[0].Blocks[0]
	if sh.Kind != "shell" || sh.Text != "git status" || sh.Detail != "On branch main" {
		t.Fatalf("shell: %+v", sh)
	}
	b := msgs[1].Blocks
	if len(b) != 2 || b[0].Kind != "notice" || b[0].Text != "Thought" || b[1].Text != "Clean tree." {
		t.Fatalf("thought marker (one for both): %s", dump(msgs[1:]))
	}
}

// A background task reporting back (seen with claude 2.1.332) is a user
// record the user never typed.
func TestTaskNotificationIsANotice(t *testing.T) {
	_, _, msgs := loadFixture(t,
		`{"type":"user","uuid":"u1","message":{"role":"user","content":"start it"}}`,
		`{"type":"user","uuid":"n1","parentUuid":"u1","message":{"role":"user","content":"<task-notification>\n<task-id>b1</task-id>\n<status>completed</status>\n<summary>Background command \"Wait\" completed (exit code 0)</summary>\n</task-notification>"}}`,
	)
	if len(msgs) != 2 {
		t.Fatalf("want 2: %s", dump(msgs))
	}
	if m := msgs[1]; m.Role != "system" || m.Blocks[0].Kind != "notice" || m.Blocks[0].Text != `Background command "Wait" completed (exit code 0)` {
		t.Fatalf("task notification: %s", dump(msgs))
	}
}
