package agy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// dataDir is where the agy CLI keeps its conversations (not ~/.gemini/
// antigravity, which belongs to the Antigravity IDE). A variable so tests
// can point it at a temp folder.
var dataDir = func() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".gemini", "antigravity-cli")
}

// DeleteHistory removes a conversation's own files. agy has no delete
// command, but session/list only reports conversations whose database still
// exists, so its shared indexes (summaries db, metadata cache) are left
// alone: they are agy's to rewrite (verified with agy 2026-11-28).
func (p *Provider) DeleteHistory(ctx context.Context, projectDir, id string) error {
	if !conversationIDRe.MatchString(id) {
		return fmt.Errorf("invalid conversation id")
	}
	root := dataDir()
	db := filepath.Join(root, "conversations", id+".db")
	// The database goes first: while an agy outside moa has it open, Windows
	// refuses the delete and nothing else is touched.
	if err := os.Remove(db); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("conversation not found")
		}
		return fmt.Errorf("agy is still using this conversation; close it first (%w)", err)
	}
	for _, f := range []string{
		filepath.Join(root, "conversations", id+".db-wal"),
		filepath.Join(root, "conversations", id+".db-shm"),
		filepath.Join(root, "annotations", id+".pbtxt"),
		filepath.Join(root, "presence", id+".lock"),
	} {
		_ = os.Remove(f)
	}
	_ = os.RemoveAll(filepath.Join(root, "brain", id))
	p.dropTitleCache()
	return nil
}
