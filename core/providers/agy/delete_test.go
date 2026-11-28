package agy

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestDeleteHistory(t *testing.T) {
	root := t.TempDir()
	old := dataDir
	dataDir = func() string { return root }
	defer func() { dataDir = old }()

	id := "b12dfa09-ff59-4b08-a6a4-18c39264d0da"
	other := "020984e5-2c98-41bd-bb74-e61d8259d624"
	write := func(rel string) {
		f := filepath.Join(root, rel)
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range []string{
		"conversations/" + id + ".db", "conversations/" + id + ".db-wal",
		"annotations/" + id + ".pbtxt", "presence/" + id + ".lock",
		"brain/" + id + "/task.md", "conversations/" + other + ".db",
		"conversation_summaries.db",
	} {
		write(rel)
	}

	p := &Provider{}
	if err := p.DeleteHistory(context.Background(), "", id); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"conversations/" + id + ".db", "conversations/" + id + ".db-wal", "annotations/" + id + ".pbtxt", "presence/" + id + ".lock", "brain/" + id} {
		if _, err := os.Stat(filepath.Join(root, rel)); !os.IsNotExist(err) {
			t.Errorf("%s still exists", rel)
		}
	}
	for _, rel := range []string{"conversations/" + other + ".db", "conversation_summaries.db"} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("%s was removed", rel)
		}
	}
	if err := p.DeleteHistory(context.Background(), "", id); err == nil {
		t.Error("deleting a missing conversation should fail")
	}
	if err := p.DeleteHistory(context.Background(), "", `..\..\x`); err == nil {
		t.Error("path-like id accepted")
	}
}

func TestParseModels(t *testing.T) {
	out := "Fetching available models...\ngemini-4-hydrogen-high\tGemini 4 Hydrogen (High)\nclaude-sonnet-4-6\tClaude Sonnet 4.6 (Thinking)\n\nweird line\n"
	got := ParseModels(out)
	if len(got) != 2 || got[0].ID != "gemini-4-hydrogen-high" || got[1].Name != "Claude Sonnet 4.6 (Thinking)" {
		t.Fatalf("got %+v", got)
	}
}
