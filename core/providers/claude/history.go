package claude

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"moa/core/providers"
	"moa/proto"
)

type historyEntry struct {
	size  int64
	mtime time.Time
	title string
	empty bool
}

// projectsRoot is where claude keeps transcripts (~/.claude/projects).
func projectsRoot() string {
	if v := os.Getenv("CLAUDE_CONFIG_DIR"); v != "" {
		return filepath.Join(v, "projects")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".claude", "projects")
}

// encodeProjectDir mirrors claude's folder naming: every character that is
// not a letter or digit becomes '-' (D:\Code\moa -> D--Code-moa).
func encodeProjectDir(dir string) string {
	var b strings.Builder
	for _, r := range dir {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

func transcriptPathFor(projectDir, sessionID string) string {
	return filepath.Join(projectsRoot(), encodeProjectDir(projectDir), sessionID+".jsonl")
}

// SessionTitle is the title History shows for the session's conversation
// (cached by file size and time, like the history list).
func (p *Provider) SessionTitle(ctx context.Context, ref providers.SessionRef) (string, error) {
	path := ref.TranscriptPath
	if path == "" && ref.AgentSessionID != "" {
		path = transcriptPathFor(ref.ProjectDir, ref.AgentSessionID)
	}
	if path == "" {
		return "", nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", nil // not written yet
	}
	p.mu.Lock()
	cached, ok := p.history[path]
	p.mu.Unlock()
	if !ok || cached.size != info.Size() || !cached.mtime.Equal(info.ModTime()) {
		title, empty := scanTitle(path)
		cached = historyEntry{size: info.Size(), mtime: info.ModTime(), title: title, empty: empty}
		p.mu.Lock()
		p.history[path] = cached
		p.mu.Unlock()
	}
	return cached.title, nil
}

func (p *Provider) ListHistory(ctx context.Context, projectDir string) ([]proto.HistoryEntry, error) {
	dir := filepath.Join(projectsRoot(), encodeProjectDir(projectDir))
	ents, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []proto.HistoryEntry{}, nil
		}
		return nil, err
	}
	type item struct {
		e     proto.HistoryEntry
		mtime time.Time
	}
	var items []item
	for _, de := range ents {
		if de.IsDir() || !strings.HasSuffix(de.Name(), ".jsonl") {
			continue
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		info, err := de.Info()
		if err != nil {
			continue
		}
		path := filepath.Join(dir, de.Name())
		p.mu.Lock()
		cached, ok := p.history[path]
		p.mu.Unlock()
		if !ok || cached.size != info.Size() || !cached.mtime.Equal(info.ModTime()) {
			title, empty := scanTitle(path)
			cached = historyEntry{size: info.Size(), mtime: info.ModTime(), title: title, empty: empty}
			p.mu.Lock()
			p.history[path] = cached
			p.mu.Unlock()
		}
		if cached.empty {
			continue
		}
		items = append(items, item{
			e:     proto.HistoryEntry{ID: strings.TrimSuffix(de.Name(), ".jsonl"), Title: cached.title, UpdatedAt: info.ModTime().UTC().Format(time.RFC3339)},
			mtime: info.ModTime(),
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].mtime.After(items[j].mtime) })
	out := make([]proto.HistoryEntry, 0, len(items))
	for _, it := range items {
		out = append(out, it.e)
	}
	return out, nil
}

// scanTitle picks the best title: the user's /rename title, then claude's
// auto title, then the first real user message. Only lines that can match are
// JSON-decoded, so large transcripts stay cheap.
func scanTitle(path string) (title string, empty bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", true
	}
	defer f.Close()
	var custom, ai, firstUser string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 32<<20)
	for sc.Scan() {
		line := sc.Bytes()
		switch {
		case bytes.Contains(line, []byte(`"type":"custom-title"`)):
			var v struct {
				CustomTitle string `json:"customTitle"`
			}
			if json.Unmarshal(line, &v) == nil && v.CustomTitle != "" {
				custom = v.CustomTitle
			}
		case bytes.Contains(line, []byte(`"type":"ai-title"`)):
			var v struct {
				AITitle string `json:"aiTitle"`
			}
			if json.Unmarshal(line, &v) == nil && v.AITitle != "" {
				ai = v.AITitle
			}
		case firstUser == "" && bytes.Contains(line, []byte(`"type":"user"`)):
			var e rawEntry
			if json.Unmarshal(line, &e) == nil && !e.IsMeta && !e.IsSidechain {
				if t := userText(e.Message.Content); t != "" {
					firstUser = t
				}
			}
		}
	}
	switch {
	case custom != "":
		return custom, false
	case ai != "":
		return ai, false
	case firstUser != "":
		return oneLine(firstUser, 80), false
	}
	return "", true
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		return string(r[:max-1]) + "…"
	}
	return s
}
