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

// LoadPrompts turns an unanswered AskUserQuestion into a structured prompt.
// Only single, single-select questions are structured (verified in spike S6:
// pressing digit N picks option N). Anything else falls back to the generic
// popup driven by the Notification hook / screen detection.
func (p *Provider) LoadPrompts(ctx context.Context, ref providers.SessionRef) ([]proto.Prompt, error) {
	msgs, err := p.LoadTranscript(ctx, ref)
	if err != nil {
		return nil, err
	}
	var out []proto.Prompt
	for _, m := range msgs {
		for _, b := range m.Blocks {
			t := b.Tool
			if t == nil || t.Name != "AskUserQuestion" || t.Status != "running" {
				continue
			}
			var in askInput
			if json.Unmarshal([]byte(t.Input), &in) != nil || len(in.Questions) != 1 || in.Questions[0].MultiSelect {
				continue
			}
			q := in.Questions[0]
			pr := proto.Prompt{ID: t.ID, SessionID: ref.MoaID, Kind: "question", Title: q.Question, AllowText: true}
			for i, o := range q.Options {
				pr.Options = append(pr.Options, proto.PromptOption{ID: strconv.Itoa(i + 1), Label: o.Label, Hint: o.Description})
			}
			out = append(out, pr)
		}
	}
	return out, nil
}

func (p *Provider) AnswerPrompt(ctx context.Context, ref providers.SessionRef, pr proto.Prompt, a proto.PromptAnswer) ([]byte, error) {
	if a.OptionID != "" {
		n, err := strconv.Atoi(a.OptionID)
		if err != nil || n < 1 || n > 9 {
			return nil, fmt.Errorf("opsi tidak valid")
		}
		return []byte(strconv.Itoa(n)), nil
	}
	if a.Text != "" {
		// The free-text choice is the entry after the listed options.
		other := len(pr.Options) + 1
		if other > 9 {
			return nil, fmt.Errorf("terlalu banyak opsi untuk jawaban teks")
		}
		return []byte(strconv.Itoa(other) + a.Text + "\r"), nil
	}
	return nil, fmt.Errorf("jawaban kosong")
}
