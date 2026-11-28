package opencode

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"moa/core/launcher"
	"moa/core/providers"
	"moa/proto"
)

type listedSession struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Updated   int64  `json:"updated"`
	Created   int64  `json:"created"`
	Directory string `json:"directory"`
}

// ListHistory uses the CLI (`opencode session list --format json`), which
// works without a running TUI. It lists every session, so filter by folder.
func (p *Provider) ListHistory(ctx context.Context, projectDir string) ([]proto.HistoryEntry, error) {
	bin, err := p.deps.Resolve("opencode")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	dir := projectDir
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		dir, _ = os.UserHomeDir()
	}
	cmd := launcher.Exec(ctx, bin, []string{"session", "list", "--format", "json"}, p.deps.Env(), dir)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("opencode session list: %v %s", err, strings.TrimSpace(errb.String()))
	}
	var all []listedSession
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &all); err != nil {
		return nil, fmt.Errorf("unrecognized session list output: %w", err)
	}
	var mine []listedSession
	for _, s := range all {
		if sameDir(s.Directory, projectDir) {
			mine = append(mine, s)
		}
	}
	sort.Slice(mine, func(i, j int) bool { return mine[i].Updated > mine[j].Updated })
	res := make([]proto.HistoryEntry, 0, len(mine))
	for _, s := range mine {
		title := s.Title
		if title == "" {
			title = "(untitled)"
		}
		res = append(res, proto.HistoryEntry{ID: s.ID, Title: providers.FirstLine(title, 80), UpdatedAt: time.UnixMilli(s.Updated).UTC().Format(time.RFC3339)})
	}
	return res, nil
}

type apiSession struct {
	ID        string `json:"id"`
	Directory string `json:"directory"`
	Time      struct {
		Created int64 `json:"created"`
		Updated int64 `json:"updated"`
	} `json:"time"`
}

// SessionTitle asks the TUI's own server for the session's title.
func (p *Provider) SessionTitle(ctx context.Context, ref providers.SessionRef) (string, error) {
	if ref.AgentSessionID == "" {
		return "", nil
	}
	var s struct {
		Title string `json:"title"`
	}
	if err := p.get(ctx, ref, "/session/"+ref.AgentSessionID, &s); err != nil {
		return "", err
	}
	return providers.FirstLine(s.Title, 80), nil
}

// ResolveSession asks the TUI's own server which session it is showing:
// the newest session for this folder updated since the TUI started.
func (p *Provider) ResolveSession(ctx context.Context, ref providers.SessionRef) (providers.SessionInfo, bool, error) {
	if ref.AgentSessionID != "" {
		return providers.SessionInfo{AgentSessionID: ref.AgentSessionID}, true, nil
	}
	var ss []apiSession
	if err := p.get(ctx, ref, "/session", &ss); err != nil {
		return providers.SessionInfo{}, false, nil // server not up yet
	}
	var best *apiSession
	for i := range ss {
		s := &ss[i]
		if !sameDir(s.Directory, ref.ProjectDir) {
			continue
		}
		if best == nil || s.Time.Updated > best.Time.Updated {
			best = s
		}
	}
	if best == nil {
		return providers.SessionInfo{}, false, nil
	}
	if ref.Mode == proto.ModeNew && time.UnixMilli(best.Time.Created).Before(ref.StartedAt.Add(-5*time.Second)) {
		return providers.SessionInfo{}, false, nil
	}
	return providers.SessionInfo{AgentSessionID: best.ID}, true, nil
}
