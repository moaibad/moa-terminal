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
	ParentID  string `json:"parentID"` // set on a subagent's child session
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

// ResolveSession asks the TUI's own server which session it is showing.
func (p *Provider) ResolveSession(ctx context.Context, ref providers.SessionRef) (providers.SessionInfo, bool, error) {
	bound := providers.SessionInfo{AgentSessionID: ref.AgentSessionID}
	var raw []json.RawMessage
	if err := p.get(ctx, ref, "/session", &raw); err != nil {
		return bound, ref.AgentSessionID != "", nil // server not up yet
	}
	ss := make([]apiSession, 0, len(raw))
	for _, r := range raw {
		var s apiSession
		if json.Unmarshal(r, &s) == nil {
			ss = append(ss, s)
		}
	}
	if ref.AgentSessionID != "" {
		// Bound: /new in the TUI starts another session, which the chat,
		// rename and delete must follow.
		if id, ok := newerSession(ss, ref); ok {
			return providers.SessionInfo{AgentSessionID: id}, true, nil
		}
		return bound, true, nil
	}
	id, ok := pickSession(ss, ref)
	if !ok {
		return providers.SessionInfo{}, false, nil
	}
	return providers.SessionInfo{AgentSessionID: id}, true, nil
}

// newerSession finds the session a bound tab's TUI moved to after /new: a
// top-level session for this folder, created since the TUI started, no
// other tab's, and created after the bound one.
func newerSession(ss []apiSession, ref providers.SessionRef) (string, bool) {
	newRef := ref
	newRef.Mode = proto.ModeNew
	id, ok := pickSession(ss, newRef)
	if !ok || id == ref.AgentSessionID {
		return "", false
	}
	var boundCreated, created int64
	for _, s := range ss {
		switch s.ID {
		case ref.AgentSessionID:
			boundCreated = s.Time.Created
		case id:
			created = s.Time.Created
		}
	}
	if created <= boundCreated {
		return "", false
	}
	return id, true
}

// pickSession chooses among the server's sessions. Child sessions (a
// subagent's, parentID set) are never what the TUI shows.
//   - new: the newest session for this folder *created* since the TUI
//     started (another tab's older conversation can be updated meanwhile)
//     that no other tab has.
//   - continue: opencode reopened the folder's most recently updated session;
//     when another tab has it, binding elsewhere would be wrong, so wait.
func pickSession(ss []apiSession, ref providers.SessionRef) (string, bool) {
	var best *apiSession
	for i := range ss {
		s := &ss[i]
		if s.ID == "" || s.ParentID != "" || !sameDir(s.Directory, ref.ProjectDir) {
			continue
		}
		if ref.Mode == proto.ModeContinue {
			if best == nil || s.Time.Updated > best.Time.Updated {
				best = s
			}
			continue
		}
		if ref.Taken[s.ID] || time.UnixMilli(s.Time.Created).Before(ref.StartedAt.Add(-2*time.Second)) {
			continue
		}
		if best == nil || s.Time.Created > best.Time.Created {
			best = s
		}
	}
	if best == nil || ref.Taken[best.ID] {
		return "", false
	}
	return best.ID, true
}
