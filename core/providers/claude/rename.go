package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"moa/core/providers"
)

// RenameHistory gives a conversation a new title. An open tab that is idle
// with no menu or dialog gets claude's own /rename typed in, so the running
// claude knows the new title too. Otherwise (no tab, busy, a dialog, or the
// typed command didn't land) it appends the same "custom-title" record
// /rename writes; appending one line keeps the rest of the transcript
// untouched.
func (p *Provider) RenameHistory(ctx context.Context, projectDir, id, title string, open *providers.OpenSession) error {
	title = providers.CleanTitle(title)
	if title == "" {
		return fmt.Errorf("title is empty")
	}
	if !sessionIDRe.MatchString(id) {
		return fmt.Errorf("invalid conversation id")
	}
	file := filepath.Join(p.projectsRoot(), encodeProjectDir(projectDir), id+".jsonl")
	if open != nil && filepath.Base(open.Ref.TranscriptPath) == id+".jsonl" {
		file = open.Ref.TranscriptPath // where claude said it writes
	}
	if _, err := os.Stat(file); err != nil {
		return fmt.Errorf("conversation not found")
	}
	if open != nil && open.TypingBlocked() == nil && p.renameThroughTab(ctx, file, title, open) {
		return nil
	}
	return p.appendTitle(file, id, title)
}

// renameThroughTab types /rename into the tab and waits for claude to record
// it, so a command that was lost (or became part of a draft) is noticed.
func (p *Provider) renameThroughTab(ctx context.Context, file, title string, open *providers.OpenSession) bool {
	info, err := os.Stat(file)
	if err != nil {
		return false
	}
	// Only what claude appends from here on counts.
	from := titleScan{offset: info.Size()}
	if err := open.Write([]byte("/rename " + title)); err != nil {
		return false
	}
	time.Sleep(400 * time.Millisecond)
	if err := open.Write([]byte("\r")); err != nil {
		return false
	}
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		time.Sleep(300 * time.Millisecond)
		if scanTitleFrom(file, from).custom == title {
			p.forgetTitle(file)
			return true
		}
	}
	return false
}

func (p *Provider) appendTitle(file, id, title string) error {
	line, err := json.Marshal(map[string]string{"type": "custom-title", "customTitle": title, "sessionId": id})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return err
	}
	p.forgetTitle(file)
	return nil
}

func (p *Provider) forgetTitle(file string) {
	p.mu.Lock()
	delete(p.history, file)
	p.mu.Unlock()
}
