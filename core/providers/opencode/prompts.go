package opencode

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"moa/core/providers"
	"moa/proto"
)

type permissionReq struct {
	ID        string   `json:"id"`
	Action    string   `json:"action"`
	Resources []string `json:"resources"`
}

type questionReq struct {
	ID        string `json:"id"`
	Questions []struct {
		Question string `json:"question"`
		Header   string `json:"header"`
		Options  []struct {
			Label       string `json:"label"`
			Description string `json:"description"`
		} `json:"options"`
		Multiple bool `json:"multiple"`
		Custom   bool `json:"custom"`
	} `json:"questions"`
}

// LoadPrompts reads pending permission and question requests from the TUI's
// API, so they can be answered from moa's popup without keystroke guessing.
func (p *Provider) LoadPrompts(ctx context.Context, ref providers.SessionRef) ([]proto.Prompt, error) {
	if ref.AgentSessionID == "" {
		return nil, nil
	}
	var out []proto.Prompt
	var perms struct {
		Data []permissionReq `json:"data"`
	}
	if err := p.get(ctx, ref, "/api/session/"+ref.AgentSessionID+"/permission", &perms); err == nil {
		for _, r := range perms.Data {
			out = append(out, proto.Prompt{
				ID: "perm:" + r.ID, SessionID: ref.MoaID, Kind: "permission",
				Title: "Izinkan " + r.Action + "?", Body: strings.Join(r.Resources, "\n"),
				Options: []proto.PromptOption{{ID: "reject", Label: "Tolak"}, {ID: "once", Label: "Izinkan sekali"}, {ID: "always", Label: "Selalu izinkan"}},
			})
		}
	}
	var qs struct {
		Data []questionReq `json:"data"`
	}
	if err := p.get(ctx, ref, "/api/session/"+ref.AgentSessionID+"/question", &qs); err == nil {
		for _, r := range qs.Data {
			if len(r.Questions) != 1 || r.Questions[0].Multiple {
				continue // multi-question forms stay in the TUI (generic popup)
			}
			q := r.Questions[0]
			pr := proto.Prompt{ID: "q:" + r.ID, SessionID: ref.MoaID, Kind: "question", Title: q.Question, AllowText: q.Custom}
			for i, o := range q.Options {
				pr.Options = append(pr.Options, proto.PromptOption{ID: strconv.Itoa(i), Label: o.Label, Hint: o.Description})
			}
			out = append(out, pr)
		}
	}
	return out, nil
}

func (p *Provider) AnswerPrompt(ctx context.Context, ref providers.SessionRef, pr proto.Prompt, a proto.PromptAnswer) ([]byte, error) {
	switch {
	case strings.HasPrefix(pr.ID, "perm:"):
		id := strings.TrimPrefix(pr.ID, "perm:")
		return nil, p.post(ctx, ref, "/api/session/"+ref.AgentSessionID+"/permission/"+id+"/reply", map[string]any{"reply": a.OptionID})
	case strings.HasPrefix(pr.ID, "q:"):
		id := strings.TrimPrefix(pr.ID, "q:")
		answer := a.Text
		if a.OptionID != "" {
			i, err := strconv.Atoi(a.OptionID)
			if err != nil || i < 0 || i >= len(pr.Options) {
				return nil, fmt.Errorf("opsi tidak valid")
			}
			answer = pr.Options[i].Label
		}
		return nil, p.post(ctx, ref, "/api/session/"+ref.AgentSessionID+"/question/"+id+"/reply", map[string]any{"answers": [][]string{{answer}}})
	}
	return nil, fmt.Errorf("prompt tidak dikenal")
}
