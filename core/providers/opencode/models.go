package opencode

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"moa/core/launcher"
	"moa/proto"
)

// ListModels runs `opencode models` (one provider/model per line; hundreds
// with 9router), cached for 10 minutes.
func (p *Provider) ListModels(ctx context.Context) ([]proto.ModelOption, error) {
	return p.models.Get(10*time.Minute, func() ([]proto.ModelOption, error) {
		bin, err := p.deps.Resolve("opencode")
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
		home, _ := os.UserHomeDir()
		cmd := launcher.Exec(ctx, bin, []string{"models"}, p.deps.Env(), home)
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("opencode models: %v %s", err, strings.TrimSpace(errb.String()))
		}
		list := ParseModels(out.String())
		if len(list) == 0 {
			return nil, fmt.Errorf("unrecognized `opencode models` output")
		}
		return list, nil
	})
}

// ParseModels keeps lines shaped like provider/model.
func ParseModels(s string) []proto.ModelOption {
	var out []proto.ModelOption
	for _, line := range strings.Split(s, "\n") {
		id := strings.TrimSpace(line)
		if id == "" || strings.ContainsAny(id, " \t") || !strings.Contains(id, "/") {
			continue
		}
		out = append(out, proto.ModelOption{ID: id, Name: id})
	}
	return out
}

// Efforts is empty: the TUI takes no --variant.
func (p *Provider) Efforts() []string { return nil }

// ResumeKeepsModel: `--session <id> --model X` still answers with the
// conversation's last model, and POST /api/session/{id}/model did not change
// the TUI's next turn either (opencode 1.19.6, verified 2026-11-28). Only the
// TUI's own /models switches a started conversation.
func (p *Provider) ResumeKeepsModel() bool { return true }
