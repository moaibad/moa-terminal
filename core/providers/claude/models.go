package claude

import (
	"context"
	"encoding/json"

	"moa/core/providers"
	"moa/proto"
)

// ListModels offers claude's aliases (`claude --help`: "an alias for the
// latest model (e.g. 'fable', 'opus', or 'sonnet')"), so the list stays right
// as new versions ship.
func (p *Provider) ListModels(ctx context.Context) ([]proto.ModelOption, error) {
	return []proto.ModelOption{
		{ID: "fable", Name: "Fable"},
		{ID: "opus", Name: "Opus"},
		{ID: "sonnet", Name: "Sonnet"},
		{ID: "haiku", Name: "Haiku"},
	}, nil
}

func (p *Provider) Efforts() []string { return providers.StandardEfforts }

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
