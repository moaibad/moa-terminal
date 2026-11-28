package opencode

import (
	"context"
	"time"

	"moa/core/providers"
)

// ModelInUse is the model of the last reply since this session started
// (fromConversation). Otherwise it is the model of an earlier reply, else the
// config's default (GET /config "model"): what the session most likely uses
// when moa did not ask for one. Names are provider/model like the TUI shows.
func (p *Provider) ModelInUse(ctx context.Context, ref providers.SessionRef) (string, bool, error) {
	if ref.AgentSessionID != "" {
		var raw []apiMessage
		if err := p.get(ctx, ref, "/session/"+ref.AgentSessionID+"/message", &raw); err != nil {
			return "", false, err
		}
		for i := len(raw) - 1; i >= 0; i-- {
			in := raw[i].Info
			if in.Role != "assistant" || in.ModelID == "" {
				continue
			}
			name := in.ModelID
			if in.ProviderID != "" {
				name = in.ProviderID + "/" + in.ModelID
			}
			return name, !time.UnixMilli(in.Time.Created).Before(ref.StartedAt), nil
		}
	}
	var cfg struct {
		Model string `json:"model"`
	}
	if err := p.get(ctx, ref, "/config", &cfg); err != nil {
		return "", false, err
	}
	return cfg.Model, false, nil
}
