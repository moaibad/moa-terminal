package opencode

import (
	"context"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"

	"moa/core/providers"
	"moa/proto"
)

type apiMessage struct {
	Info struct {
		ID         string `json:"id"`
		Role       string `json:"role"`
		ModelID    string `json:"modelID"`    // assistant messages
		ProviderID string `json:"providerID"` // assistant messages
		Time       struct {
			Created   int64 `json:"created"`
			Completed int64 `json:"completed"`
		} `json:"time"`
		// Why an assistant message ended early; its shape varies by error,
		// so it is read leniently (messageError).
		Error  json.RawMessage `json:"error"`
		Cost   float64         `json:"cost"`
		Tokens struct {
			Input     int64 `json:"input"`
			Output    int64 `json:"output"`
			Reasoning int64 `json:"reasoning"`
		} `json:"tokens"`
	} `json:"info"`
	Parts []apiPart `json:"parts"`
}

type apiPart struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Text   string `json:"text"`
	Tool   string `json:"tool"`
	CallID string `json:"callID"`
	State  struct {
		Status   string          `json:"status"`
		Title    string          `json:"title"`
		Input    json.RawMessage `json:"input"`
		Output   string          `json:"output"`
		Error    string          `json:"error"`
		Metadata json.RawMessage `json:"metadata"`
	} `json:"state"`
	Synthetic bool `json:"synthetic"`
}

func (p *Provider) LoadTranscript(ctx context.Context, ref providers.SessionRef) ([]proto.Message, error) {
	if ref.AgentSessionID == "" {
		return nil, nil
	}
	raw, err := p.messages(ctx, ref, ref.AgentSessionID)
	if err != nil {
		return nil, err
	}
	return buildMessages(raw), nil
}

func buildMessages(raw []apiMessage) []proto.Message {
	out := make([]proto.Message, 0, len(raw))
	for _, m := range raw {
		msg := proto.Message{ID: m.Info.ID, Role: m.Info.Role}
		if m.Info.Time.Created > 0 {
			msg.Time = time.UnixMilli(m.Info.Time.Created).UTC().Format(time.RFC3339)
		}
		for _, pt := range m.Parts {
			switch pt.Type {
			case "text":
				if pt.Synthetic || strings.TrimSpace(pt.Text) == "" {
					continue
				}
				msg.Blocks = append(msg.Blocks, proto.Block{Kind: "text", Text: pt.Text})
			case "reasoning":
				if strings.TrimSpace(pt.Text) != "" {
					msg.Blocks = append(msg.Blocks, proto.Block{Kind: "thinking", Text: pt.Text})
				}
			case "tool":
				msg.Blocks = append(msg.Blocks, proto.Block{Kind: "tool", Tool: toolBlock(pt)})
			}
		}
		if b, ok := messageError(m.Info.Error); ok {
			msg.Blocks = append(msg.Blocks, b)
		}
		if msg.Role == "assistant" {
			msg.Stats = messageStats(m)
		}
		if msg.Role == "user" && len(msg.Blocks) == 0 {
			continue
		}
		out = append(out, msg)
	}
	return out
}

// messageError turns an assistant message's error into a notice. A stop the
// user asked for is an interruption, not a failure.
func messageError(raw json.RawMessage) (proto.Block, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return proto.Block{}, false
	}
	var e struct {
		Name string `json:"name"`
		Data struct {
			Message string `json:"message"`
		} `json:"data"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(raw, &e)
	if e.Name == "MessageAbortedError" {
		return proto.Block{Kind: "notice", Text: "Interrupted", Level: "faint"}, true
	}
	text := strings.TrimSpace(e.Data.Message)
	if text == "" {
		text = strings.TrimSpace(e.Message)
	}
	name := strings.TrimSuffix(e.Name, "Error")
	switch {
	case text != "" && name != "":
		text = name + ": " + text
	case text == "" && name != "":
		text = name
	case text == "":
		text = "The agent stopped with an error"
	}
	return proto.Block{Kind: "notice", Text: providers.Truncate(text, providers.MaxToolOutput), Level: "error"}, true
}

func messageStats(m apiMessage) *proto.MessageStats {
	s := proto.MessageStats{
		InputTokens:  m.Info.Tokens.Input,
		OutputTokens: m.Info.Tokens.Output + m.Info.Tokens.Reasoning,
		Cost:         m.Info.Cost,
	}
	if c, d := m.Info.Time.Created, m.Info.Time.Completed; c > 0 && d > c {
		s.DurationMs = d - c
	}
	if s == (proto.MessageStats{}) {
		return nil
	}
	return &s
}

type toolArgs struct {
	FilePath  string `json:"filePath"`
	OldString string `json:"oldString"`
	NewString string `json:"newString"`
	Content   string `json:"content"`
	Command   string `json:"command"`
	Pattern   string `json:"pattern"`
	URL       string `json:"url"`
}

func toolBlock(pt apiPart) *proto.ToolBlock {
	t := &proto.ToolBlock{ID: pt.CallID, Name: pt.Tool, Title: pt.State.Title, Input: providers.Truncate(providers.PrettyJSON(pt.State.Input), providers.MaxToolInput)}
	switch pt.State.Status {
	case "completed":
		t.Status = "done"
	case "error":
		t.Status = "error"
	default:
		t.Status = "running"
	}
	out := pt.State.Output
	if out == "" {
		out = pt.State.Error
	}
	t.Output = providers.Truncate(out, providers.MaxToolOutput)
	var a toolArgs
	_ = json.Unmarshal(pt.State.Input, &a)
	switch pt.Tool {
	case "read":
		t.Title, t.Detail = "Reading "+a.FilePath, a.FilePath
	case "edit":
		t.Title, t.Detail = "Editing "+a.FilePath, a.FilePath
		t.Diff = &proto.Diff{File: a.FilePath, Old: providers.Truncate(a.OldString, providers.MaxToolOutput), New: providers.Truncate(a.NewString, providers.MaxToolOutput)}
	case "write":
		t.Title, t.Detail = "Writing "+a.FilePath, a.FilePath
		t.Diff = &proto.Diff{File: a.FilePath, New: providers.Truncate(a.Content, providers.MaxToolOutput)}
	case "bash":
		t.Title, t.Detail = "Running "+providers.FirstLine(a.Command, 80), providers.FirstLine(a.Command, 120)
	case "grep":
		t.Title, t.Detail = "Searching \""+a.Pattern+"\"", a.Pattern
	case "glob":
		t.Title, t.Detail = "Finding files "+a.Pattern, a.Pattern
	case "webfetch":
		t.Title, t.Detail = "Opening "+a.URL, a.URL
	}
	if t.Diff != nil {
		var meta struct {
			Diff string `json:"diff"`
		}
		_ = json.Unmarshal(pt.State.Metadata, &meta)
		if hunks, cut := unifiedHunks(meta.Diff); len(hunks) > 0 {
			t.Diff = &proto.Diff{File: t.Diff.File, Hunks: hunks, Truncated: cut}
		}
	}
	if strings.TrimSpace(t.Title) == "" {
		t.Title = pt.Tool
	}
	return t
}

const maxDiffLines = 400

var hunkHeadRe = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

// unifiedHunks reads the unified diff opencode keeps for an edit. Lines
// outside a hunk (file headers, "\ No newline") are skipped.
func unifiedHunks(diff string) (hunks []proto.DiffHunk, truncated bool) {
	lines := 0
	for _, l := range strings.Split(strings.ReplaceAll(diff, "\r\n", "\n"), "\n") {
		if m := hunkHeadRe.FindStringSubmatch(l); m != nil {
			o, _ := strconv.Atoi(m[1])
			n, _ := strconv.Atoi(m[2])
			hunks = append(hunks, proto.DiffHunk{OldStart: o, NewStart: n})
			continue
		}
		if len(hunks) == 0 || l == "" || !strings.ContainsAny(l[:1], " +-") {
			continue
		}
		if lines >= maxDiffLines {
			return hunks, true
		}
		h := &hunks[len(hunks)-1]
		h.Lines = append(h.Lines, l)
		lines++
	}
	return hunks, false
}

// TranscriptBeta: the chat comes from opencode's TUI API, which is not a stable interface and has dropped or delayed messages.
func (p *Provider) TranscriptBeta() bool { return true }
