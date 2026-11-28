package agy

import (
	"context"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"moa/core/acp"
	"moa/core/providers"
	"moa/proto"
)

// normDir makes agy's "/C:/Users/x" and Windows "C:\Users\x" comparable.
func normDir(s string) string {
	s = strings.TrimSpace(s)
	if u, err := url.PathUnescape(s); err == nil {
		s = u
	}
	s = strings.TrimPrefix(s, "file://")
	if len(s) >= 3 && s[0] == '/' && s[2] == ':' {
		s = s[1:]
	}
	s = filepath.Clean(filepath.FromSlash(s))
	return strings.ToLower(strings.TrimRight(s, `\/`))
}

func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

func (p *Provider) projectSessions(ctx context.Context, projectDir string) ([]acp.SessionInfo, error) {
	all, err := p.acp.ListSessions(ctx, projectDir)
	if err != nil {
		return nil, err
	}
	want := normDir(projectDir)
	var out []acp.SessionInfo
	for _, s := range all {
		if normDir(s.Cwd) == want {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return parseTime(out[i].UpdatedAt).After(parseTime(out[j].UpdatedAt)) })
	return out, nil
}

// freshSessions is a session/list from a one-shot ACP process, reused for
// 20s: it sees titles renamed in the TUI, which the long-lived client misses.
func (p *Provider) freshSessions(ctx context.Context, projectDir string) ([]acp.SessionInfo, error) {
	p.freshMu.Lock()
	defer p.freshMu.Unlock()
	if p.fresh == nil || time.Since(p.freshAt) > 20*time.Second {
		all, err := acp.OneShotList(ctx, p.startACP, p.deps.Log, projectDir)
		if err != nil {
			return nil, err
		}
		p.fresh, p.freshAt = all, time.Now()
	}
	want := normDir(projectDir)
	var out []acp.SessionInfo
	for _, s := range p.fresh {
		if normDir(s.Cwd) == want {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return parseTime(out[i].UpdatedAt).After(parseTime(out[j].UpdatedAt)) })
	return out, nil
}

func (p *Provider) dropTitleCache() {
	p.freshMu.Lock()
	p.fresh = nil
	p.freshMu.Unlock()
}

func (p *Provider) ListHistory(ctx context.Context, projectDir string) ([]proto.HistoryEntry, error) {
	ss, err := p.freshSessions(ctx, projectDir)
	if err != nil {
		return nil, err
	}
	out := make([]proto.HistoryEntry, 0, len(ss))
	for _, s := range ss {
		title := strings.TrimSpace(s.Title)
		if title == "" {
			title = "(untitled)"
		}
		out = append(out, proto.HistoryEntry{ID: s.SessionID, Title: providers.FirstLine(title, 80), UpdatedAt: s.UpdatedAt})
	}
	return out, nil
}

// SessionTitle is the conversation's title from ACP session/list.
func (p *Provider) SessionTitle(ctx context.Context, ref providers.SessionRef) (string, error) {
	if ref.AgentSessionID == "" {
		return "", nil
	}
	ss, err := p.freshSessions(ctx, ref.ProjectDir)
	if err != nil {
		return "", err
	}
	for _, s := range ss {
		if s.SessionID == ref.AgentSessionID {
			return providers.FirstLine(s.Title, 80), nil
		}
	}
	return "", nil
}

// ResolveSession finds the conversation a new/continued TUI is writing to:
// the newest one in this folder that changed after the session started.
func (p *Provider) ResolveSession(ctx context.Context, ref providers.SessionRef) (providers.SessionInfo, bool, error) {
	if ref.AgentSessionID != "" {
		return providers.SessionInfo{AgentSessionID: ref.AgentSessionID}, true, nil
	}
	ss, err := p.projectSessions(ctx, ref.ProjectDir)
	if err != nil || len(ss) == 0 {
		return providers.SessionInfo{}, false, err
	}
	newest := ss[0]
	if ref.Mode == proto.ModeNew && parseTime(newest.UpdatedAt).Before(ref.StartedAt.Add(-5*time.Second)) {
		return providers.SessionInfo{}, false, nil // nothing typed yet
	}
	return providers.SessionInfo{AgentSessionID: newest.SessionID}, true, nil
}
