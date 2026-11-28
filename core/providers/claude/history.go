package claude

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"moa/core/providers"
	"moa/proto"
)

// historyEntry caches a transcript's title scan by file size and time. claude
// only appends, so a grown file is scanned from where the last scan stopped.
type historyEntry struct {
	size  int64
	mtime time.Time
	scan  titleScan
}

// maxTitleLine bounds one transcript line read for a title; longer lines
// (pasted images, huge tool output) are skipped, not read.
var maxTitleLine = 32 << 20 // a variable so tests can lower it

// projectsRoot is where claude keeps transcripts (~/.claude/projects). It
// reads CLAUDE_CONFIG_DIR from the fresh user environment, the one sessions
// get, not the daemon's own (which may predate a change).
func (p *Provider) projectsRoot() string {
	get := os.Getenv
	if p.deps.Env != nil {
		get = p.deps.Env().Get
	}
	if v := get("CLAUDE_CONFIG_DIR"); v != "" {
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

func (p *Provider) transcriptPathFor(projectDir, sessionID string) string {
	return filepath.Join(p.projectsRoot(), encodeProjectDir(projectDir), sessionID+".jsonl")
}

// SessionTitle is the title History shows for the session's conversation.
func (p *Provider) SessionTitle(ctx context.Context, ref providers.SessionRef) (string, error) {
	path := ref.TranscriptPath
	if path == "" && ref.AgentSessionID != "" {
		path = p.transcriptPathFor(ref.ProjectDir, ref.AgentSessionID)
	}
	if path == "" {
		return "", nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", nil // not written yet
	}
	title, _ := p.titleOf(path, info)
	return title, nil
}

// titleOf returns a transcript's title, rescanning only what changed: nothing
// when size and time match, the appended bytes when it grew.
func (p *Provider) titleOf(path string, info os.FileInfo) (string, bool) {
	p.mu.Lock()
	cached, ok := p.history[path]
	p.mu.Unlock()
	if !ok || cached.size != info.Size() || !cached.mtime.Equal(info.ModTime()) {
		from := cached.scan
		if !ok || info.Size() < cached.size {
			from = titleScan{} // new or rewritten: start over
		}
		cached = historyEntry{size: info.Size(), mtime: info.ModTime(), scan: scanTitleFrom(path, from)}
		p.mu.Lock()
		p.history[path] = cached
		p.mu.Unlock()
	}
	return cached.scan.result()
}

func (p *Provider) ListHistory(ctx context.Context, projectDir string) ([]proto.HistoryEntry, error) {
	dir := filepath.Join(p.projectsRoot(), encodeProjectDir(projectDir))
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
		title, empty := p.titleOf(filepath.Join(dir, de.Name()), info)
		if empty {
			continue
		}
		items = append(items, item{
			e:     proto.HistoryEntry{ID: strings.TrimSuffix(de.Name(), ".jsonl"), Title: title, UpdatedAt: info.ModTime().UTC().Format(time.RFC3339)},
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

// titleScan is what a title scan found so far, and how far it read.
type titleScan struct {
	offset                int64 // bytes up to the end of the last complete line
	custom, ai, firstUser string
	skipped               bool // a line too long to read was passed over
}

// result picks the best title: the user's /rename title, then claude's auto
// title, then the first real user message. empty means nothing worth listing.
func (t titleScan) result() (title string, empty bool) {
	switch {
	case t.custom != "":
		return t.custom, false
	case t.ai != "":
		return t.ai, false
	case t.firstUser != "":
		return oneLine(t.firstUser, 80), false
	case t.skipped:
		// A line too big to read is still a conversation: list it.
		return "(untitled)", false
	}
	return "", true
}

func scanTitle(path string) (title string, empty bool) {
	return scanTitleFrom(path, titleScan{}).result()
}

// scanTitleFrom continues a scan at t.offset. Only lines that can match are
// JSON-decoded, so large transcripts stay cheap. A trailing line without its
// newline is read but not counted as consumed: it may still be growing.
func scanTitleFrom(path string, t titleScan) titleScan {
	f, err := os.Open(path)
	if err != nil {
		return t
	}
	defer f.Close()
	if _, err := f.Seek(t.offset, io.SeekStart); err != nil {
		return titleScan{}
	}
	r := bufio.NewReaderSize(f, 64<<10)
	var (
		line  []byte
		n     int64
		long  bool
		parts bool
	)
	for {
		chunk, err := r.ReadSlice('\n')
		n += int64(len(chunk))
		if err == bufio.ErrBufferFull {
			if !long {
				line, parts = append(line, chunk...), true
				long = len(line) > maxTitleLine
			}
			continue
		}
		full := chunk
		if parts && !long {
			full = append(line, chunk...)
		}
		complete := err == nil
		switch {
		case long:
			t.skipped = true
		case len(full) > maxTitleLine:
			t.skipped = true
		case len(bytes.TrimSpace(full)) > 0:
			t.take(full)
		}
		if !complete {
			return t // EOF (or a read error): keep the partial line for next time
		}
		t.offset += n
		line, n, long, parts = line[:0], 0, false, false
	}
}

// take folds one transcript line into the scan.
func (t *titleScan) take(line []byte) {
	switch {
	case bytes.Contains(line, []byte(`"type":"custom-title"`)):
		var v struct {
			CustomTitle string `json:"customTitle"`
		}
		if decodeTolerant(line, &v) && v.CustomTitle != "" {
			t.custom = v.CustomTitle
		}
	case bytes.Contains(line, []byte(`"type":"ai-title"`)):
		var v struct {
			AITitle string `json:"aiTitle"`
		}
		if decodeTolerant(line, &v) && v.AITitle != "" {
			t.ai = v.AITitle
		}
	case t.firstUser == "" && bytes.Contains(line, []byte(`"type":"user"`)):
		var e rawEntry
		if decodeTolerant(line, &e) && e.Type == "user" && !e.IsMeta && !e.IsSidechain {
			if s := userText(e.Message.Content); s != "" {
				t.firstUser = s
			}
		}
	}
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		return string(r[:max-1]) + "…"
	}
	return s
}

// decodeTolerant decodes JSON, accepting a value of an unexpected type in
// some field: encoding/json still fills every other field then, so one odd
// field costs only itself, not the whole record.
func decodeTolerant(b []byte, v any) bool {
	err := json.Unmarshal(b, v)
	if err == nil {
		return true
	}
	_, typeErr := err.(*json.UnmarshalTypeError)
	return typeErr
}
