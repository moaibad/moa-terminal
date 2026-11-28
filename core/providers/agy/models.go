package agy

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

// ListModels runs `agy models` (id<TAB>name per line, after a
// "Fetching…" line), cached for 10 minutes.
func (p *Provider) ListModels(ctx context.Context) ([]proto.ModelOption, error) {
	return p.models.Get(10*time.Minute, func() ([]proto.ModelOption, error) {
		bin, err := p.deps.Resolve("agy")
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
			return nil, fmt.Errorf("agy models: %v %s", err, strings.TrimSpace(errb.String()))
		}
		list := ParseModels(out.String())
		if len(list) == 0 {
			return nil, fmt.Errorf("unrecognized `agy models` output")
		}
		return list, nil
	})
}

// ParseModels reads `agy models` output; lines without a tab are skipped.
func ParseModels(s string) []proto.ModelOption {
	var out []proto.ModelOption
	for _, line := range strings.Split(s, "\n") {
		id, name, ok := strings.Cut(strings.TrimSpace(line), "\t")
		id, name = strings.TrimSpace(id), strings.TrimSpace(name)
		if !ok || id == "" || strings.ContainsAny(id, " ") {
			continue
		}
		if name == "" {
			name = id
		}
		out = append(out, proto.ModelOption{ID: id, Name: name})
	}
	return out
}

func (p *Provider) Efforts() []string { return providers.StandardEfforts }
