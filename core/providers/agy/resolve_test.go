package agy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"moa/core/acp"
	"moa/core/providers"
	"moa/proto"
)

func TestPickConversation(t *testing.T) {
	start := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	at := func(d time.Duration) string { return start.Add(d).Format(time.RFC3339Nano) }
	ss := []acp.SessionInfo{ // newest first
		{SessionID: "other-tab", UpdatedAt: at(30 * time.Second)},
		{SessionID: "old-but-busy", UpdatedAt: at(20 * time.Second)},
		{SessionID: "mine", UpdatedAt: at(10 * time.Second)},
		{SessionID: "ancient", UpdatedAt: at(-time.Hour)},
	}
	existed := map[string]bool{"old-but-busy": true, "ancient": true}
	taken := map[string]bool{"other-tab": true}

	if id, ok := pickConversation(ss, proto.ModeNew, start, existed, taken); !ok || id != "mine" {
		t.Fatalf("new: got %q %v", id, ok)
	}
	// Without a launch snapshot, only other tabs are excluded.
	if id, _ := pickConversation(ss, proto.ModeNew, start, nil, taken); id != "old-but-busy" {
		t.Fatalf("no snapshot: got %q", id)
	}
	// Nothing changed since launch: not resolved yet.
	if _, ok := pickConversation(ss[3:], proto.ModeNew, start, nil, nil); ok {
		t.Fatal("an old conversation was taken for a new tab")
	}
	// Continue reopens the newest; if another tab has it, wait.
	if _, ok := pickConversation(ss, proto.ModeContinue, start, nil, taken); ok {
		t.Fatal("continue bound past a taken conversation")
	}
	if id, _ := pickConversation(ss[1:], proto.ModeContinue, start, nil, nil); id != "old-but-busy" {
		t.Fatalf("continue: got %q", id)
	}
}

func TestConversationsOnDisk(t *testing.T) {
	root := t.TempDir()
	old := dataDir
	dataDir = func() string { return root }
	defer func() { dataDir = old }()
	if conversationsOnDisk() != nil {
		t.Fatal("missing folder should give nil")
	}
	conv := filepath.Join(root, "conversations")
	_ = os.MkdirAll(conv, 0o755)
	for _, f := range []string{"b12dfa09-ff59-4b08-a6a4-18c39264d0da.db", "b12dfa09-ff59-4b08-a6a4-18c39264d0da.db-wal", "notes.txt"} {
		_ = os.WriteFile(filepath.Join(conv, f), []byte("x"), 0o644)
	}
	ids := conversationsOnDisk()
	if len(ids) != 1 || !ids["b12dfa09-ff59-4b08-a6a4-18c39264d0da"] {
		t.Fatalf("%v", ids)
	}
}

func TestRenameLockBlocksResume(t *testing.T) {
	p := New(providers.Deps{})
	id := "b12dfa09-ff59-4b08-a6a4-18c39264d0da"
	unlock, err := p.lockRename(id, `D:\Code\demo`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.lockRename(id, `D:\Code\demo`); err == nil {
		t.Fatal("second rename of the same conversation allowed")
	}
	if !errors.Is(p.renameConflict(proto.ModeResume, id, `D:\Code\demo`), errRenameInProcess) {
		t.Fatal("resume during a hidden rename allowed")
	}
	if !errors.Is(p.renameConflict(proto.ModeContinue, "", `d:\code\demo\`), errRenameInProcess) {
		t.Fatal("continue in the folder of a hidden rename allowed")
	}
	if p.renameConflict(proto.ModeNew, "", `D:\Code\demo`) != nil {
		t.Fatal("new tab refused")
	}
	unlock()
	if p.renameConflict(proto.ModeResume, id, `D:\Code\demo`) != nil {
		t.Fatal("lock not released")
	}
}

func TestRenameOpenTabRefusesUnsafeScreens(t *testing.T) {
	p := New(providers.Deps{})
	id := "b12dfa09-ff59-4b08-a6a4-18c39264d0da"
	var typed []string
	open := &providers.OpenSession{
		Write: func(b []byte) error { typed = append(typed, string(b)); return nil },
		Busy:  func() bool { return false },
		Tail: func() []byte {
			return []byte("Do you trust the files in this folder?\n↑/↓ Navigate · enter Confirm")
		},
	}
	err := p.RenameHistory(context.Background(), `D:\Code\demo`, id, "New name", open)
	if err == nil || !strings.Contains(err.Error(), "dialog") {
		t.Fatalf("dialog: err %v", err)
	}
	open.Tail = func() []byte { return []byte("> ") }
	open.Busy = func() bool { return true }
	if err := p.RenameHistory(context.Background(), `D:\Code\demo`, id, "New name", open); err == nil || !strings.Contains(err.Error(), "busy") {
		t.Fatalf("busy: err %v", err)
	}
	if len(typed) != 0 {
		t.Fatalf("typed into an unsafe tab: %q", typed)
	}
}

func TestRenameHiddenNeedsProjectFolder(t *testing.T) {
	p := New(providers.Deps{})
	err := p.RenameHistory(context.Background(), filepath.Join(t.TempDir(), "gone"), "b12dfa09-ff59-4b08-a6a4-18c39264d0da", "x", nil)
	if err == nil || !strings.Contains(err.Error(), "project folder not found") {
		t.Fatalf("err %v", err)
	}
}

func TestOutputTailRemembersDialog(t *testing.T) {
	o := &outputTail{max: 64}
	o.write([]byte("Do you trust this folder? (y/n)\n"))
	o.write([]byte(strings.Repeat("redraw\n", 40)))
	if !o.sawDialog() {
		t.Fatal("a dialog that scrolled away was forgotten")
	}
	if len(o.buf) > 64 {
		t.Fatalf("tail not bounded: %d", len(o.buf))
	}
}
