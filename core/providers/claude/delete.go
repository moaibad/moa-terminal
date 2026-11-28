package claude

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// claude names conversations by UUID; anything else must never reach a path.
var sessionIDRe = regexp.MustCompile(`^[0-9a-fA-F-]{8,64}$`)

// DeleteHistory removes a conversation's transcript (and the folder claude
// keeps beside it for subagents/tool results) from ~/.claude/projects.
func (p *Provider) DeleteHistory(ctx context.Context, projectDir, id string) error {
	if !sessionIDRe.MatchString(id) {
		return fmt.Errorf("invalid conversation id")
	}
	dir := filepath.Join(p.projectsRoot(), encodeProjectDir(projectDir))
	file := filepath.Join(dir, id+".jsonl")
	if err := os.Remove(file); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("conversation not found")
		}
		return err
	}
	_ = os.RemoveAll(filepath.Join(dir, id))
	p.mu.Lock()
	delete(p.history, file)
	p.mu.Unlock()
	return nil
}
