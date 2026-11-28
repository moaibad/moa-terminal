package opencode

import (
	"context"
	"encoding/json"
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
			Created int64 `json:"created"`
		} `json:"time"`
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
		Status string          `json:"status"`
		Title  string          `json:"title"`
		Input  json.RawMessage `json:"input"`
		Output string          `json:"output"`
		Error  string          `json:"error"`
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
		if msg.Role == "user" && len(msg.Blocks) == 0 {
			continue
		}
		out = append(out, msg)
	}
	return out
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
		t.Title = "Reading " + a.FilePath
	case "edit":
		t.Title = "Editing " + a.FilePath
		t.Diff = &proto.Diff{File: a.FilePath, Old: providers.Truncate(a.OldString, providers.MaxToolOutput), New: providers.Truncate(a.NewString, providers.MaxToolOutput)}
	case "write":
		t.Title = "Writing " + a.FilePath
		t.Diff = &proto.Diff{File: a.FilePath, New: providers.Truncate(a.Content, providers.MaxToolOutput)}
	case "bash":
		t.Title = "Running " + providers.FirstLine(a.Command, 80)
	case "grep":
		t.Title = "Searching \"" + a.Pattern + "\""
	case "glob":
		t.Title = "Finding files " + a.Pattern
	case "webfetch":
		t.Title = "Opening " + a.URL
	}
	if strings.TrimSpace(t.Title) == "" {
		t.Title = pt.Tool
	}
	return t
}

// TranscriptBeta: the chat comes from opencode's TUI API, which is not a stable interface and has dropped or delayed messages.
func (p *Provider) TranscriptBeta() bool { return true }
