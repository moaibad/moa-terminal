package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"strings"
	"sync"

	"moa/core/providers"
	"moa/proto"
)

// The jsonl transcript is an internal claude format. Rule: read only what we
// recognise and silently skip everything else.

type rawEntry struct {
	Type        string `json:"type"`
	UUID        string `json:"uuid"`
	Timestamp   string `json:"timestamp"`
	IsMeta      bool   `json:"isMeta"`
	IsSidechain bool   `json:"isSidechain"`
	Message     struct {
		ID      string          `json:"id"`
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type rawBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	Thinking  string          `json:"thinking"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

type transcriptState struct {
	mu      sync.Mutex
	path    string
	offset  int64
	partial []byte
	msgs    []*proto.Message
	byID    map[string]*proto.Message
	tools   map[string]*proto.ToolBlock
	snap    []proto.Message
	dirty   bool
}

func newTranscriptState(path string) *transcriptState {
	return &transcriptState{path: path, byID: map[string]*proto.Message{}, tools: map[string]*proto.ToolBlock{}, dirty: true}
}

func (p *Provider) LoadTranscript(ctx context.Context, ref providers.SessionRef) ([]proto.Message, error) {
	path := ref.TranscriptPath
	if path == "" && ref.AgentSessionID != "" {
		path = p.transcriptPathFor(ref.ProjectDir, ref.AgentSessionID)
	}
	if path == "" {
		return nil, nil
	}
	p.mu.Lock()
	st := p.transcripts[ref.MoaID]
	if st == nil || st.path != path {
		st = newTranscriptState(path) // new session or /clear switched files
		p.transcripts[ref.MoaID] = st
	}
	p.mu.Unlock()
	st.mu.Lock()
	defer st.mu.Unlock()
	if err := st.readMore(); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return st.snapshot(), nil
}

// Forget drops cached state when a session ends.
func (p *Provider) Forget(moaID string) {
	p.mu.Lock()
	delete(p.transcripts, moaID)
	delete(p.pending, moaID)
	p.mu.Unlock()
}

func (st *transcriptState) readMore() error {
	f, err := os.Open(st.path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Size() < st.offset { // truncated/rewritten: start over
		fresh := newTranscriptState(st.path)
		st.offset, st.partial, st.msgs, st.byID, st.tools, st.snap, st.dirty = 0, nil, nil, fresh.byID, fresh.tools, nil, true
	}
	if info.Size() == st.offset {
		return nil
	}
	if _, err := f.Seek(st.offset, io.SeekStart); err != nil {
		return err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	st.offset += int64(len(data))
	data = append(st.partial, data...)
	lines := bytes.Split(data, []byte("\n"))
	st.partial = append([]byte(nil), lines[len(lines)-1]...)
	for _, line := range lines[:len(lines)-1] {
		st.apply(bytes.TrimSpace(line))
	}
	return nil
}

func (st *transcriptState) snapshot() []proto.Message {
	if !st.dirty && st.snap != nil {
		return st.snap
	}
	out := make([]proto.Message, 0, len(st.msgs))
	for _, m := range st.msgs {
		c := *m
		c.Blocks = make([]proto.Block, len(m.Blocks))
		for i, b := range m.Blocks {
			c.Blocks[i] = b
			if b.Tool != nil {
				t := *b.Tool
				c.Blocks[i].Tool = &t
			}
		}
		out = append(out, c)
	}
	st.snap, st.dirty = out, false
	return out
}

func (st *transcriptState) apply(line []byte) {
	if len(line) == 0 {
		return
	}
	var e rawEntry
	if !decodeTolerant(line, &e) || e.IsSidechain {
		return
	}
	switch e.Type {
	case "user":
		if e.IsMeta {
			return
		}
		st.applyUser(e)
	case "assistant":
		st.applyAssistant(e)
	}
}

func (st *transcriptState) applyUser(e rawEntry) {
	blocks, ok := decodeBlocks(e.Message.Content)
	if !ok {
		if t := userText(e.Message.Content); t != "" {
			st.add(&proto.Message{ID: e.UUID, Role: "user", Time: e.Timestamp, Blocks: []proto.Block{{Kind: "text", Text: t}}})
		}
		return
	}
	var texts []string
	for _, b := range blocks {
		switch b.Type {
		case "tool_result":
			if t := st.tools[b.ToolUseID]; t != nil {
				t.Output = truncate(contentText(b.Content), maxOutput)
				t.Status = "done"
				if b.IsError {
					t.Status = "error"
				}
				st.dirty = true
			}
		case "text":
			if t := cleanUserText(b.Text); t != "" {
				texts = append(texts, t)
			}
		case "image":
			texts = append(texts, "[image]")
		}
	}
	if len(texts) > 0 {
		st.add(&proto.Message{ID: e.UUID, Role: "user", Time: e.Timestamp, Blocks: []proto.Block{{Kind: "text", Text: strings.Join(texts, "\n")}}})
	}
}

func (st *transcriptState) applyAssistant(e rawEntry) {
	blocks, ok := decodeBlocks(e.Message.Content)
	if !ok {
		return
	}
	id := e.Message.ID
	if id == "" {
		id = e.UUID
	}
	m := st.byID[id]
	if m == nil {
		m = &proto.Message{ID: id, Role: "assistant", Time: e.Timestamp}
		st.add(m)
	}
	for _, b := range blocks {
		switch b.Type {
		case "text":
			if strings.TrimSpace(b.Text) != "" {
				m.Blocks = append(m.Blocks, proto.Block{Kind: "text", Text: b.Text})
			}
		case "thinking":
			if strings.TrimSpace(b.Thinking) != "" {
				m.Blocks = append(m.Blocks, proto.Block{Kind: "thinking", Text: b.Thinking})
			}
		case "tool_use":
			t := toolBlock(b.ID, b.Name, b.Input)
			st.tools[b.ID] = t
			m.Blocks = append(m.Blocks, proto.Block{Kind: "tool", Tool: t})
		}
	}
	st.dirty = true
}

// decodeBlocks reads a content array one block at a time, so a block of an
// unknown shape (or with an odd field) is skipped alone. ok=false means the
// content is not an array (e.g. a plain string).
func decodeBlocks(raw json.RawMessage) ([]rawBlock, bool) {
	var elems []json.RawMessage
	if json.Unmarshal(raw, &elems) != nil {
		return nil, false
	}
	blocks := make([]rawBlock, 0, len(elems))
	for _, el := range elems {
		var b rawBlock
		if decodeTolerant(el, &b) && b.Type != "" {
			blocks = append(blocks, b)
		}
	}
	return blocks, true
}

func (st *transcriptState) add(m *proto.Message) {
	if m.ID == "" {
		return
	}
	if _, dup := st.byID[m.ID]; dup {
		return
	}
	st.byID[m.ID] = m
	st.msgs = append(st.msgs, m)
	st.dirty = true
}

var (
	reminderRe = regexp.MustCompile(`(?s)<system-reminder>.*?</system-reminder>`)
	cmdNameRe  = regexp.MustCompile(`(?s)<command-name>(.*?)</command-name>`)
	cmdArgsRe  = regexp.MustCompile(`(?s)<command-args>(.*?)</command-args>`)
)

// userText extracts the human-typed text from a user message content (string
// or blocks). Slash commands are shown as "/cmd args"; local command output
// and injected reminders are dropped.
func userText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return cleanUserText(s)
	}
	blocks, ok := decodeBlocks(raw)
	if !ok {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		if b.Type == "text" {
			if t := cleanUserText(b.Text); t != "" {
				parts = append(parts, t)
			}
		}
	}
	return strings.Join(parts, "\n")
}

func cleanUserText(s string) string {
	if strings.Contains(s, "<local-command-stdout>") || strings.Contains(s, "<local-command-caveat>") {
		return ""
	}
	if m := cmdNameRe.FindStringSubmatch(s); m != nil {
		out := strings.TrimSpace(m[1])
		if a := cmdArgsRe.FindStringSubmatch(s); a != nil && strings.TrimSpace(a[1]) != "" {
			out += " " + strings.TrimSpace(a[1])
		}
		return out
	}
	return strings.TrimSpace(reminderRe.ReplaceAllString(s, ""))
}

func contentText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	blocks, ok := decodeBlocks(raw)
	if !ok {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		switch b.Type {
		case "text":
			parts = append(parts, b.Text)
		case "image":
			parts = append(parts, "[image]")
		}
	}
	return strings.Join(parts, "\n")
}
