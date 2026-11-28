package agy

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"moa/core/launcher"
	"moa/proto"
)

func (p *Provider) PollInterval() time.Duration { return 5 * time.Minute }

// PollUsage runs `agy -p /usage`: a built-in command that calls no model,
// costs no quota and leaves no history entry (verified 2026-11-28).
func (p *Provider) PollUsage(ctx context.Context) ([]proto.UsageWindow, error) {
	bin, err := p.deps.Resolve("agy")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	home, _ := os.UserHomeDir()
	cmd := launcher.Exec(ctx, bin, []string{"-p", "/usage"}, p.deps.Env(), home)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("agy /usage: %v %s", err, strings.TrimSpace(errb.String()))
	}
	ws := ParseUsage(out.String())
	if len(ws) == 0 {
		return nil, fmt.Errorf("format /usage tidak dikenal")
	}
	return ws, nil
}

// ParseUsage reads lines "group \t limit name \t NN% | disabled \t reset".
func ParseUsage(s string) []proto.UsageWindow {
	var out []proto.UsageWindow
	for _, line := range strings.Split(s, "\n") {
		cols := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(cols) < 3 {
			continue
		}
		w := proto.UsageWindow{Group: strings.TrimSpace(cols[0]), Name: shortName(cols[1]), Kind: "remaining"}
		v := strings.TrimSpace(cols[2])
		switch {
		case strings.EqualFold(v, "disabled"):
			w.Disabled = true
		case strings.HasSuffix(v, "%"):
			f, err := strconv.ParseFloat(strings.TrimSuffix(v, "%"), 64)
			if err != nil {
				continue
			}
			w.Pct = f
		default:
			continue
		}
		if len(cols) > 3 {
			if t, err := time.Parse(time.RFC3339, strings.TrimSpace(cols[3])); err == nil {
				w.ResetsAt = t.UTC().Format(time.RFC3339)
			}
		}
		out = append(out, w)
	}
	return out
}

func shortName(s string) string {
	s = strings.TrimSpace(s)
	l := strings.ToLower(s)
	switch {
	case strings.Contains(l, "five hour"):
		return "5 jam"
	case strings.Contains(l, "weekly"):
		return "Mingguan"
	}
	return s
}
