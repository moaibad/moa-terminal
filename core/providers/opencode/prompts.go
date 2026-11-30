package opencode

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"moa/core/providers"
	"moa/proto"
)

// opencode keeps what the agent waits on in two places. The TUI's question
// tool and its permission asks are listed by GET /question and GET
// /permission (every session, each request naming its sessionID) and
// answered at /question/{id}/reply and /permission/{id}/reply. The
// session-scoped /api/session/{id}/question and /permission stay empty for
// them (opencode 1.19.6, 2026-11-30: a question asked by the TUI showed only
// in /question), so a question never reached moa's card. Both are read, the
// older place first, each request once.

type questionInfo struct {
	Question string `json:"question"`
	Header   string `json:"header"`
	Options  []struct {
		Label       string `json:"label"`
		Description string `json:"description"`
	} `json:"options"`
	Multiple bool `json:"multiple"`
	// Custom (a typed answer allowed) is left out when it is the default,
	// which is true: the TUI then offers "Type your own answer".
	Custom *bool `json:"custom"`
}

type questionReq struct {
	ID        string         `json:"id"`
	SessionID string         `json:"sessionID"`
	Questions []questionInfo `json:"questions"`
}

// permissionReq is a permission ask as GET /permission lists it.
type permissionReq struct {
	ID         string   `json:"id"`
	SessionID  string   `json:"sessionID"`
	Permission string   `json:"permission"`
	Patterns   []string `json:"patterns"`
}

// apiPermissionReq is one as /api/session/{id}/permission lists it.
type apiPermissionReq struct {
	ID        string   `json:"id"`
	Action    string   `json:"action"`
	Resources []string `json:"resources"`
}

var permissionOptions = []proto.PromptOption{{ID: "reject", Label: "Deny"}, {ID: "once", Label: "Allow once"}, {ID: "always", Label: "Always allow"}}

// LoadPrompts reads the session's pending permission and question requests
// from the TUI's API, so they can be answered from moa's card without
// keystroke guessing.
func (p *Provider) LoadPrompts(ctx context.Context, ref providers.SessionRef) ([]proto.Prompt, error) {
	sid := ref.AgentSessionID
	if sid == "" {
		return nil, nil
	}
	var out []proto.Prompt
	seen := map[string]bool{}
	add := func(pr proto.Prompt) {
		if !seen[pr.ID] {
			seen[pr.ID] = true
			out = append(out, pr)
		}
	}

	var perms []permissionReq
	if err := p.get(ctx, ref, "/permission", &perms); err == nil {
		for _, r := range perms {
			if r.SessionID == sid {
				add(proto.Prompt{ID: "perm:" + r.ID, SessionID: ref.MoaID, Kind: "permission",
					Title: "Allow " + r.Permission + "?", Body: strings.Join(r.Patterns, "\n"), Options: permissionOptions})
			}
		}
	}
	var apiPerms struct {
		Data []apiPermissionReq `json:"data"`
	}
	if err := p.get(ctx, ref, "/api/session/"+sid+"/permission", &apiPerms); err == nil {
		for _, r := range apiPerms.Data {
			add(proto.Prompt{ID: "perm:" + r.ID, SessionID: ref.MoaID, Kind: "permission",
				Title: "Allow " + r.Action + "?", Body: strings.Join(r.Resources, "\n"), Options: permissionOptions})
		}
	}

	var qs []questionReq
	if err := p.get(ctx, ref, "/question", &qs); err == nil {
		for _, r := range qs {
			if r.SessionID == sid {
				if pr, ok := questionPrompt(ref, r); ok {
					add(pr)
				}
			}
		}
	}
	var apiQs struct {
		Data []questionReq `json:"data"`
	}
	if err := p.get(ctx, ref, "/api/session/"+sid+"/question", &apiQs); err == nil {
		for _, r := range apiQs.Data {
			if pr, ok := questionPrompt(ref, r); ok {
				add(pr)
			}
		}
	}
	return out, nil
}

// questionPrompt is a request as a card: one question with one pick is a
// list of options; anything else (several questions, or one taking several
// picks) is a form, answered whole.
func questionPrompt(ref providers.SessionRef, r questionReq) (proto.Prompt, bool) {
	if len(r.Questions) == 0 {
		return proto.Prompt{}, false
	}
	pr := proto.Prompt{ID: "q:" + r.ID, SessionID: ref.MoaID, Kind: "question", Title: r.Questions[0].Question}
	if len(r.Questions) == 1 && !r.Questions[0].Multiple {
		q := r.Questions[0]
		pr.AllowText = allowsText(q)
		pr.Options = promptOptions(q)
		return pr, true
	}
	for _, q := range r.Questions {
		pr.Questions = append(pr.Questions, proto.PromptQuestion{Header: q.Header, Title: q.Question,
			Options: promptOptions(q), Multiple: q.Multiple, AllowText: allowsText(q)})
	}
	return pr, true
}

func allowsText(q questionInfo) bool { return q.Custom == nil || *q.Custom }

func promptOptions(q questionInfo) []proto.PromptOption {
	out := []proto.PromptOption{}
	for i, o := range q.Options {
		out = append(out, proto.PromptOption{ID: strconv.Itoa(i), Label: o.Label, Hint: o.Description})
	}
	return out
}

// AnswerPrompt replies where opencode listed the request: the older
// endpoint first, the session-scoped one when that refuses the id.
func (p *Provider) AnswerPrompt(ctx context.Context, ref providers.SessionRef, pr proto.Prompt, a proto.PromptAnswer) ([][]byte, error) {
	sid := ref.AgentSessionID
	switch {
	case strings.HasPrefix(pr.ID, "perm:"):
		id := strings.TrimPrefix(pr.ID, "perm:")
		body := map[string]any{"reply": a.OptionID}
		if err := p.post(ctx, ref, "/permission/"+id+"/reply", body); err == nil {
			return nil, nil
		}
		return nil, p.post(ctx, ref, "/api/session/"+sid+"/permission/"+id+"/reply", body)
	case strings.HasPrefix(pr.ID, "q:"):
		id := strings.TrimPrefix(pr.ID, "q:")
		if len(pr.Questions) > 0 {
			answers, err := formAnswers(pr.Questions, a.Answers)
			if err != nil {
				return nil, err
			}
			return nil, p.replyQuestion(ctx, ref, id, answers)
		}
		answer := a.Text
		if a.OptionID != "" {
			i, err := strconv.Atoi(a.OptionID)
			if err != nil || i < 0 || i >= len(pr.Options) {
				return nil, fmt.Errorf("invalid option")
			}
			answer = pr.Options[i].Label
		}
		return nil, p.replyQuestion(ctx, ref, id, [][]string{{answer}})
	}
	return nil, fmt.Errorf("unknown prompt")
}

func (p *Provider) replyQuestion(ctx context.Context, ref providers.SessionRef, id string, answers [][]string) error {
	body := map[string]any{"answers": answers}
	if err := p.post(ctx, ref, "/question/"+id+"/reply", body); err == nil {
		return nil
	}
	return p.post(ctx, ref, "/api/session/"+ref.AgentSessionID+"/question/"+id+"/reply", body)
}

// formAnswers checks a form's answers against its questions: one entry per
// question, each answered, one pick only where only one is allowed, and
// typed text only where the question takes it.
func formAnswers(qs []proto.PromptQuestion, answers [][]string) ([][]string, error) {
	if len(answers) != len(qs) {
		return nil, fmt.Errorf("%d answers for %d questions", len(answers), len(qs))
	}
	out := make([][]string, len(qs))
	for i, q := range qs {
		var picks []string
		for _, a := range answers[i] {
			if a = strings.TrimSpace(a); a == "" {
				continue
			}
			if !q.AllowText && !slices.ContainsFunc(q.Options, func(o proto.PromptOption) bool { return o.Label == a }) {
				return nil, fmt.Errorf("question %d takes only its options", i+1)
			}
			picks = append(picks, a)
		}
		if len(picks) == 0 {
			return nil, fmt.Errorf("question %d has no answer", i+1)
		}
		if len(picks) > 1 && !q.Multiple {
			return nil, fmt.Errorf("question %d takes one answer", i+1)
		}
		out[i] = picks
	}
	return out, nil
}
