package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"sync"

	"moa/core/providers"
	"moa/proto"
)

// The jsonl transcript is an internal claude format. Rule: read only what we
// recognise and silently skip everything else.

type rawEntry struct {
	Type        string          `json:"type"`
	Subtype     string          `json:"subtype"`
	UUID        string          `json:"uuid"`
	ParentUUID  json.RawMessage `json:"parentUuid"` // absent, null or a uuid
	LogicalUUID string          `json:"logicalParentUuid"`
	Timestamp   string          `json:"timestamp"`
	IsMeta      bool            `json:"isMeta"`
	IsSidechain bool            `json:"isSidechain"`
	IsCompact   bool            `json:"isCompactSummary"`
	DurationMs  int64           `json:"durationMs"`
	Message     struct {
		ID      string          `json:"id"`
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
		Usage   struct {
			OutputTokens int64 `json:"output_tokens"`
		} `json:"usage"`
	} `json:"message"`
	Attachment    json.RawMessage `json:"attachment"`
	ToolUseResult json.RawMessage `json:"toolUseResult"`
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
	Source    struct {
		Type      string `json:"type"`
		MediaType string `json:"media_type"`
		Data      string `json:"data"`
	} `json:"source"`
}

type transcriptState struct {
	mu      sync.Mutex
	path    string
	offset  int64
	partial []byte
	msgs    []*proto.Message
	byID    map[string]*proto.Message
	tools   map[string]*proto.ToolBlock
	chain   chain
	images  map[string]imageLoc // by ImageRef.ID
	// line is where the record being applied sits in the file, so its
	// images can be read again on demand.
	line    imageLoc
	compact *proto.Message // the last "Conversation compacted" notice
	queued  []string       // queued prompts shown, see queuedEcho
	snap    []proto.Message
	dirty   bool
}

func newTranscriptState(path string) *transcriptState {
	st := &transcriptState{path: path}
	st.reset()
	return st
}

func (st *transcriptState) reset() {
	st.offset, st.partial, st.msgs, st.snap, st.compact, st.queued, st.dirty = 0, nil, nil, nil, nil, nil, true
	st.byID, st.tools, st.chain, st.images = map[string]*proto.Message{}, map[string]*proto.ToolBlock{}, newChain(), map[string]imageLoc{}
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
	st, seen := p.transcripts[ref.MoaID]
	if seen && st == nil {
		// Forgotten: a load that started before the tab closed must not
		// bring its state back.
		p.mu.Unlock()
		return nil, nil
	}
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

// Forget drops cached state when a session ends. The id stays in the map
// with a nil state, a tombstone that wins over a load still running (moa
// session ids are never reused; LoadPrompts treats nil as "no state").
func (p *Provider) Forget(moaID string) {
	p.mu.Lock()
	p.transcripts[moaID] = nil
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
		st.reset()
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
	start := st.offset - int64(len(st.partial))
	st.offset += int64(len(data))
	data = append(st.partial, data...)
	lines := bytes.Split(data, []byte("\n"))
	st.partial = append([]byte(nil), lines[len(lines)-1]...)
	for _, line := range lines[:len(lines)-1] {
		st.line = imageLoc{offset: start, length: len(line)}
		st.apply(bytes.TrimSpace(line))
		start += int64(len(line)) + 1
	}
	return nil
}

// snapshot copies the visible messages: only those on the conversation's
// active branch (a rewind in the TUI leaves the old branch in the file).
func (st *transcriptState) snapshot() []proto.Message {
	if !st.dirty && st.snap != nil {
		return st.snap
	}
	visible := st.chain.visible()
	out := make([]proto.Message, 0, len(st.msgs))
	for _, m := range st.msgs {
		if !visible(m.ID) || emptyMessage(m) {
			continue
		}
		out = append(out, copyMessage(m))
	}
	st.snap, st.dirty = out, false
	return out
}

// copyMessage deep-copies what later records may still change, so a
// published snapshot never shares memory with the parser.
func copyMessage(m *proto.Message) proto.Message {
	c := *m
	if m.Stats != nil {
		s := *m.Stats
		c.Stats = &s
	}
	c.Blocks = make([]proto.Block, len(m.Blocks))
	for i, b := range m.Blocks {
		c.Blocks[i] = b
		if b.Tool != nil {
			t := *b.Tool
			if t.Diff != nil {
				d := *t.Diff
				t.Diff = &d
			}
			c.Blocks[i].Tool = &t
		}
	}
	return c
}

// emptyMessage: an assistant message whose records so far held only blank
// text, e.g. a response that is still streaming its first block.
func emptyMessage(m *proto.Message) bool {
	for _, b := range m.Blocks {
		if b.Kind != "text" && b.Kind != "thinking" || b.Text != "" {
			return false
		}
	}
	return m.Role == "assistant" || len(m.Blocks) == 0
}

func (st *transcriptState) add(m *proto.Message, recUUID string) {
	if m.ID == "" {
		return
	}
	if _, dup := st.byID[m.ID]; dup {
		return
	}
	st.byID[m.ID] = m
	st.msgs = append(st.msgs, m)
	st.chain.own(m.ID, recUUID)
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
