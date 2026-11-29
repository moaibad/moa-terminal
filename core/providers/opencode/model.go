package opencode

import (
	"context"
	"time"

	"moa/core/providers"
)

// ModelInUse is the model of the last reply since this session started, or
// since moa last switched its model (fromConversation). Otherwise it is the model of an earlier reply, else the
// config's default (GET /config "model"): what the session most likely uses
// when moa did not ask for one. Names are provider/model like the TUI shows.
func (p *Provider) ModelInUse(ctx context.Context, ref providers.SessionRef) (string, bool, error) {
	if ref.AgentSessionID != "" {
		raw, err := p.messages(ctx, ref, ref.AgentSessionID)
		if err != nil {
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
			// After moa switched the model in place, only a reply since
			// then shows the model in use.
			since := ref.StartedAt
			if ref.ModelSetAt.After(since) {
				since = ref.ModelSetAt
			}
			return name, !time.UnixMilli(in.Time.Created).Before(since), nil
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
