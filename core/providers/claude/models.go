package claude

import (
	"context"
	"encoding/json"
	"slices"

	"moa/core/providers"
	"moa/proto"
)

// ListModels offers claude's aliases (`claude --help`: "an alias for the
// latest model (e.g. 'fable', 'opus', or 'sonnet')"), so the list stays right
// as new versions ship. The aliases name the current generation, which takes
// every effort level (low…max, per the API's model table).
func (p *Provider) ListModels(ctx context.Context) ([]proto.ModelOption, error) {
	list := []proto.ModelOption{
		{ID: "fable", Name: "Fable"},
		{ID: "opus", Name: "Opus"},
		{ID: "sonnet", Name: "Sonnet"},
		{ID: "haiku", Name: "Haiku"},
	}
	for i := range list {
		list[i].Efforts = slices.Clone(providers.StandardEfforts)
	}
	return list, nil
}

// Efforts are the levels offered with the default model.
func (p *Provider) Efforts() []string { return providers.StandardEfforts }

// PerModelEfforts: each alias lists its own levels.
func (p *Provider) PerModelEfforts() bool { return true }

// ModelFromStatusline reads the model's display name ("Opus 5.5").
func (p *Provider) ModelFromStatusline(payload []byte) (string, bool) {
	var s statusPayload
	if json.Unmarshal(payload, &s) != nil || s.Model.DisplayName == "" {
		return "", false
	}
	return s.Model.DisplayName, true
}

// TurnFromHook: a submitted prompt starts a turn, Stop ends it.
func (p *Provider) TurnFromHook(payload []byte) (bool, bool) {
	var h struct {
		HookEventName string `json:"hook_event_name"`
	}
	if json.Unmarshal(payload, &h) != nil {
		return false, false
	}
	switch h.HookEventName {
	case "UserPromptSubmit":
		return true, true
	case "Stop", "SessionStart":
		return false, true
	}
	return false, false
}
