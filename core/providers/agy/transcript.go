package agy

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"moa/core/acp"
	"moa/core/providers"
	"moa/proto"
)

// acpUpdate covers the session/update variants moa renders; others are ignored.
type acpUpdate struct {
	SessionUpdate string          `json:"sessionUpdate"`
	Content       json.RawMessage `json:"content"`
	ToolCallID    string          `json:"toolCallId"`
	Title         string          `json:"title"`
	Kind          string          `json:"kind"`
	Status        string          `json:"status"`
	RawInput      json.RawMessage `json:"rawInput"`
	RawOutput     json.RawMessage `json:"rawOutput"`
	Entries       []struct {
		Content string `json:"content"`
		Status  string `json:"status"`
	} `json:"entries"`
}

type contentBlock struct {
	Type    string `json:"type"`
	Text    string `json:"text"`
	Path    string `json:"path"`
	OldText string `json:"oldText"`
	NewText string `json:"newText"`
	Content *struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
}

// TranscriptTiming: every load starts a fresh `agy acp` process, so refresh
// only once output settles, at most every 3s, and rarely when idle.
func (p *Provider) TranscriptTiming() (time.Duration, time.Duration, time.Duration) {
	return 3 * time.Second, 30 * time.Second, 1200 * time.Millisecond
}

func (p *Provider) LoadTranscript(ctx context.Context, ref providers.SessionRef) ([]proto.Message, error) {
	if ref.AgentSessionID == "" {
		return nil, nil
	}
	ups, err := acp.OneShotLoad(ctx, p.startACP, p.deps.Log, ref.AgentSessionID, ref.ProjectDir)
	if err != nil {
		return nil, err
	}
	msgs := buildMessages(ups)
	scopeIDs(msgs, ref.AgentSessionID)
	p.keepLoaded(ref, msgs)
	return msgs, nil
}

// scopeIDs ties agy's positional message ids to their conversation: after
// /clear the tab moves to a new conversation whose "m0" is another message,
// and the chat (pending bubbles, keyed rendering) must see it as new.
func scopeIDs(msgs []proto.Message, conversation string) {
	scope := conversation
	if len(scope) > 8 {
		scope = scope[:8]
	}
	for i := range msgs {
		msgs[i].ID = scope + "-" + msgs[i].ID
	}
}

// keepLoaded caches a load, unless the tab was forgotten meanwhile: Forget
// leaves an empty entry (a real one always has an agent id), so a load that
// outlived its tab can't bring the tab's state back.
func (p *Provider) keepLoaded(ref providers.SessionRef, msgs []proto.Message) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if prev, seen := p.loaded[ref.MoaID]; !seen || prev.agentID != "" {
		p.loaded[ref.MoaID] = loadedTranscript{agentID: ref.AgentSessionID, msgs: msgs}
	}
}

// buildMessages folds the replayed update stream into chat messages:
// consecutive chunks of the same kind are merged.
func buildMessages(ups []json.RawMessage) []proto.Message {
	var (
		msgs  []proto.Message
		tools = map[string][2]int{} // toolCallId -> (msg, block)
	)
	cur := func(role string) *proto.Message {
		if len(msgs) == 0 || msgs[len(msgs)-1].Role != role {
			msgs = append(msgs, proto.Message{ID: fmt.Sprintf("m%d", len(msgs)), Role: role})
		}
		return &msgs[len(msgs)-1]
	}
	appendText := func(role, kind, text string) {
		if text == "" {
			return
		}
		m := cur(role)
		if n := len(m.Blocks); n > 0 && m.Blocks[n-1].Kind == kind {
			m.Blocks[n-1].Text += text
			return
		}
		m.Blocks = append(m.Blocks, proto.Block{Kind: kind, Text: text})
	}
	for _, raw := range ups {
		var u acpUpdate
		if json.Unmarshal(raw, &u) != nil {
			continue
		}
		switch u.SessionUpdate {
		case "user_message_chunk":
			appendText("user", "text", chunkText(u.Content))
		case "agent_message_chunk":
			appendText("assistant", "text", chunkText(u.Content))
		case "agent_thought_chunk":
			appendText("assistant", "thinking", chunkText(u.Content))
		case "plan":
			// agy sends the whole plan on every change: it replaces the
			// one shown rather than repeating below it.
			todos := make([]proto.TodoItem, 0, len(u.Entries))
			for _, e := range u.Entries {
				todos = append(todos, proto.TodoItem{Text: e.Content, Status: e.Status})
			}
			m := cur("assistant")
			replaced := false
			for i := range m.Blocks {
				if m.Blocks[i].Kind == "todos" {
					m.Blocks[i].Todos, replaced = todos, true
				}
			}
			if !replaced && len(todos) > 0 {
				m.Blocks = append(m.Blocks, proto.Block{Kind: "todos", Todos: todos})
			}
		case "tool_call":
			m := cur("assistant")
			t := &proto.ToolBlock{ID: u.ToolCallID, Name: u.Kind, Title: u.Title, Status: toolStatus(u.Status)}
			if t.Title == "" {
				t.Title = u.Kind
			}
			t.Input = providers.Truncate(providers.PrettyJSON(u.RawInput), providers.MaxToolInput)
			applyToolContent(t, u.Content)
			unanswered(t)
			m.Blocks = append(m.Blocks, proto.Block{Kind: "tool", Tool: t})
			tools[u.ToolCallID] = [2]int{len(msgs) - 1, len(m.Blocks) - 1}
		case "tool_call_update":
			pos, ok := tools[u.ToolCallID]
			if !ok {
				continue
			}
			t := msgs[pos[0]].Blocks[pos[1]].Tool
			if u.Status != "" {
				t.Status, t.Note = toolStatus(u.Status), ""
			}
			if u.Title != "" {
				t.Title = u.Title
			}
			applyToolContent(t, u.Content)
			if t.Output == "" && len(u.RawOutput) > 0 {
				t.Output = providers.Truncate(providers.PrettyJSON(u.RawOutput), providers.MaxToolOutput)
			}
			unanswered(t)
		}
	}
	return msgs
}

func chunkText(raw json.RawMessage) string {
	var c contentBlock
	if json.Unmarshal(raw, &c) != nil {
		return ""
	}
	if c.Type == "text" {
		return c.Text
	}
	return ""
}

func applyToolContent(t *proto.ToolBlock, raw json.RawMessage) {
	var blocks []contentBlock
	if json.Unmarshal(raw, &blocks) != nil {
		return
	}
	var texts []string
	for _, b := range blocks {
		switch b.Type {
		case "diff":
			t.Diff = &proto.Diff{File: b.Path}
			if hunks, cut := lineHunks(b.OldText, b.NewText); len(hunks) > 0 {
				t.Diff.Hunks, t.Diff.Truncated = hunks, cut
			} else {
				t.Diff.Old, t.Diff.New = providers.Truncate(b.OldText, providers.MaxToolOutput), providers.Truncate(b.NewText, providers.MaxToolOutput)
			}
		case "content":
			if b.Content != nil && b.Content.Type == "text" {
				texts = append(texts, b.Content.Text)
			}
		}
	}
	if len(texts) > 0 {
		t.Output = providers.Truncate(strings.Join(texts, "\n"), providers.MaxToolOutput)
	}
}

// agy answers its own ask_question in the TUI and keeps no "waiting" state
// for it: a question still on screen, and one the user walked away from, are
// both stored as failed with no reason given. Nothing went wrong there, so
// the row says so quietly instead of turning red.
func unanswered(t *proto.ToolBlock) {
	if t.Status == "error" && t.Output == "" && strings.Contains(t.Title, "ask_question") {
		t.Status, t.Note = "done", "not answered"
	}
}

func toolStatus(s string) string {
	switch s {
	case "completed":
		return "done"
	case "failed":
		return "error"
	}
	return "running"
}

// TranscriptBeta: agy writes no transcript file: the chat is rebuilt by loading the conversation over ACP, which lags behind the TUI and sometimes misses a turn.
func (p *Provider) TranscriptBeta() bool { return true }
