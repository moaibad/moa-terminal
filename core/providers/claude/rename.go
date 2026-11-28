package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"moa/core/providers"
)

// RenameHistory appends the same "custom-title" record claude's own /rename
// writes, so claude and moa both show the new title. Appending one line keeps
// the rest of the transcript untouched.
func (p *Provider) RenameHistory(ctx context.Context, projectDir, id, title string, open *providers.OpenSession) error {
	title = strings.TrimSpace(strings.ReplaceAll(title, "\n", " "))
	if title == "" {
		return fmt.Errorf("title is empty")
	}
	if !sessionIDRe.MatchString(id) {
		return fmt.Errorf("invalid conversation id")
	}
	file := filepath.Join(projectsRoot(), encodeProjectDir(projectDir), id+".jsonl")
	if _, err := os.Stat(file); err != nil {
		return fmt.Errorf("conversation not found")
	}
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
	p.mu.Lock()
	delete(p.history, file)
	p.mu.Unlock()
	return nil
}
