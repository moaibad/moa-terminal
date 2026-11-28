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

// How old a one-shot session/list may be. Titles and history can wait for a
// rename to show; resolving a new tab's conversation should not.
const (
	titleListAge   = 20 * time.Second
	resolveListAge = 3 * time.Second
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

// allSessions is session/list from a one-shot ACP process, reused while it is
// younger than maxAge. A one-shot process sees titles renamed in the TUI
// (a long-lived one misses them) and does not linger holding a few hundred
// MB. Only one listing runs at a time: callers arriving meanwhile wait for it
// instead of starting their own, without holding the lock during the call.
func (p *Provider) allSessions(ctx context.Context, cwd string, maxAge time.Duration) ([]acp.SessionInfo, error) {
	for {
		p.freshMu.Lock()
		if p.fresh != nil && time.Since(p.freshAt) <= maxAge {
			list := p.fresh
			p.freshMu.Unlock()
			return list, nil
		}
		if wait := p.freshWait; wait != nil {
			p.freshMu.Unlock()
			select {
			case <-wait:
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		done := make(chan struct{})
		p.freshWait = done
		gen := p.freshGen
		p.freshMu.Unlock()

		list, err := acp.OneShotList(ctx, p.startACP, p.deps.Log, cwd)

		p.freshMu.Lock()
		p.freshWait = nil
		close(done)
		// A listing that started before a rename may carry the old title.
		if err == nil && gen == p.freshGen {
			p.fresh, p.freshAt = list, time.Now()
		}
		p.freshMu.Unlock()
		if err != nil {
			return nil, err
		}
		return list, nil
	}
}

// freshSessions is allSessions for one folder, newest first.
func (p *Provider) freshSessions(ctx context.Context, projectDir string, maxAge time.Duration) ([]acp.SessionInfo, error) {
	all, err := p.allSessions(ctx, projectDir, maxAge)
	if err != nil {
		return nil, err
	}
	return inFolder(all, projectDir), nil
}

func inFolder(all []acp.SessionInfo, projectDir string) []acp.SessionInfo {
	want := normDir(projectDir)
	var out []acp.SessionInfo
	for _, s := range all {
		if normDir(s.Cwd) == want {
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return parseTime(out[i].UpdatedAt).After(parseTime(out[j].UpdatedAt)) })
	return out
}

func (p *Provider) dropTitleCache() {
	p.freshMu.Lock()
	p.fresh = nil
	p.freshGen++
	p.freshMu.Unlock()
}

// dropTitleCacheSoon drops the cache now and again shortly: agy may persist
// a /rename a moment after it is typed, and a listing in between would keep
// the old title for the whole cache lifetime.
func (p *Provider) dropTitleCacheSoon() {
	p.dropTitleCache()
	time.AfterFunc(3*time.Second, p.dropTitleCache)
}

func (p *Provider) ListHistory(ctx context.Context, projectDir string) ([]proto.HistoryEntry, error) {
	ss, err := p.freshSessions(ctx, projectDir, titleListAge)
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
	ss, err := p.freshSessions(ctx, ref.ProjectDir, titleListAge)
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

// ResolveSession finds the conversation a new/continued TUI is writing to.
func (p *Provider) ResolveSession(ctx context.Context, ref providers.SessionRef) (providers.SessionInfo, bool, error) {
	age := resolveListAge
	if ref.AgentSessionID != "" {
		age = titleListAge // a bound tab shares the title listing's cache
	}
	ss, err := p.freshSessions(ctx, ref.ProjectDir, age)
	if err != nil && ref.AgentSessionID != "" {
		return providers.SessionInfo{AgentSessionID: ref.AgentSessionID}, true, err
	}
	if err != nil || len(ss) == 0 {
		return providers.SessionInfo{}, false, err
	}
	p.mu.Lock()
	existed := p.existed[ref.MoaID]
	skip := map[string]bool{}
	for id := range p.renaming {
		skip[id] = true
	}
	p.mu.Unlock()
	for id := range ref.Taken {
		skip[id] = true
	}
	if ref.AgentSessionID != "" {
		// Bound: /clear or /new in the TUI starts another conversation,
		// which the chat, rename and delete must follow.
		if id, ok := newerConversation(ss, ref.AgentSessionID, ref.StartedAt, existed, skip); ok {
			return providers.SessionInfo{AgentSessionID: id}, true, nil
		}
		return providers.SessionInfo{AgentSessionID: ref.AgentSessionID}, true, nil
	}
	id, ok := pickConversation(ss, ref.Mode, ref.StartedAt, existed, skip)
	if !ok {
		return providers.SessionInfo{}, false, nil
	}
	return providers.SessionInfo{AgentSessionID: id}, true, nil
}

// pickConversation chooses from a folder's conversations (newest first).
//   - continue: agy reopened the newest one; if another tab (or a rename) has
//     it, binding this tab elsewhere would show the wrong conversation, so
//     wait instead.
//   - new: the newest one changed since launch that was not on disk before
//     launch (existed; nil when unknown) and is not skipped (other tabs'
//     conversations, ones being renamed).
func pickConversation(ss []acp.SessionInfo, mode proto.SessionMode, startedAt time.Time, existed, skip map[string]bool) (string, bool) {
	if len(ss) == 0 {
		return "", false
	}
	if mode == proto.ModeContinue {
		if skip[ss[0].SessionID] {
			return "", false
		}
		return ss[0].SessionID, true
	}
	for _, s := range ss {
		if parseTime(s.UpdatedAt).Before(startedAt.Add(-5 * time.Second)) {
			return "", false // sorted: everything after is older still
		}
		if skip[s.SessionID] || existed[s.SessionID] {
			continue
		}
		return s.SessionID, true
	}
	return "", false
}

// newerConversation finds the conversation a bound tab's TUI moved to after
// /clear or /new: the newest one (ss is newest first) that this tab started
// (not on disk at launch, not another tab's, not being renamed). If that is
// still the bound one, nothing moved. Unknown launch state (existed nil)
// never moves a tab: another agy outside moa may write in the same folder.
func newerConversation(ss []acp.SessionInfo, bound string, startedAt time.Time, existed, skip map[string]bool) (string, bool) {
	if existed == nil {
		return "", false
	}
	for _, s := range ss {
		if s.SessionID == bound {
			return "", false
		}
		if parseTime(s.UpdatedAt).Before(startedAt.Add(-5 * time.Second)) {
			return "", false
		}
		if skip[s.SessionID] || existed[s.SessionID] {
			continue
		}
		return s.SessionID, true
	}
	return "", false
}
