package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"moa/core/providers"
	"moa/proto"
)

type askInput struct {
	Questions []struct {
		Question string `json:"question"`
		Header   string `json:"header"`
		Options  []struct {
			Label       string `json:"label"`
			Description string `json:"description"`
		} `json:"options"`
		MultiSelect bool `json:"multiSelect"`
	} `json:"questions"`
}

type hookToolPayload struct {
	HookEventName string          `json:"hook_event_name"`
	ToolName      string          `json:"tool_name"`
	ToolInput     json.RawMessage `json:"tool_input"`
	ToolUseID     string          `json:"tool_use_id"`
}

// PromptsFromHook tracks the pending AskUserQuestion from PreToolUse (set) and
// PostToolUse / a new prompt / end of turn (clear). Only single,
// single-select questions are structured: pressing digit N picks option N
// (spike S6). Anything else is left to the generic popup.
func (p *Provider) PromptsFromHook(moaID string, payload []byte) ([]proto.Prompt, bool) {
	var h hookToolPayload
	if json.Unmarshal(payload, &h) != nil {
		return nil, false
	}
	switch h.HookEventName {
	case "PreToolUse":
		if h.ToolName != "AskUserQuestion" {
			return nil, false
		}
		var in askInput
		if json.Unmarshal(h.ToolInput, &in) != nil || len(in.Questions) != 1 || in.Questions[0].MultiSelect {
			return nil, false
		}
		q := in.Questions[0]
		pr := proto.Prompt{ID: h.ToolUseID, SessionID: moaID, Kind: "question", Title: q.Question, AllowText: true}
		if pr.ID == "" {
			pr.ID = "ask"
		}
		for i, o := range q.Options {
			pr.Options = append(pr.Options, proto.PromptOption{ID: strconv.Itoa(i + 1), Label: o.Label, Hint: o.Description})
		}
		p.setPending(moaID, []proto.Prompt{pr})
		return []proto.Prompt{pr}, true
	case "PostToolUse", "UserPromptSubmit", "Stop", "SessionStart":
		p.setPending(moaID, nil)
		return []proto.Prompt{}, true
	}
	return nil, false
}

func (p *Provider) setPending(moaID string, ps []proto.Prompt) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if ps == nil {
		delete(p.pending, moaID)
		return
	}
	p.pending[moaID] = ps
}

// LoadPrompts returns what the hooks reported (polling keeps it in sync).
func (p *Provider) LoadPrompts(ctx context.Context, ref providers.SessionRef) ([]proto.Prompt, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]proto.Prompt(nil), p.pending[ref.MoaID]...), nil
}

func (p *Provider) AnswerPrompt(ctx context.Context, ref providers.SessionRef, pr proto.Prompt, a proto.PromptAnswer) ([][]byte, error) {
	if a.OptionID != "" {
		n, err := strconv.Atoi(a.OptionID)
		if err != nil || n < 1 || n > 9 {
			return nil, fmt.Errorf("invalid option")
		}
		return [][]byte{[]byte(strconv.Itoa(n))}, nil
	}
	if a.Text != "" {
		// The free-text choice ("Type something") is the entry right after
		// the listed options; it opens a text field, so pause before typing.
		other := len(pr.Options) + 1
		if other > 9 {
			return nil, fmt.Errorf("too many options for a typed answer")
		}
		return [][]byte{[]byte(strconv.Itoa(other)), []byte(a.Text), []byte("\r")}, nil
	}
	return nil, fmt.Errorf("empty answer")
}
