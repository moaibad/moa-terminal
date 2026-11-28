package claude

import (
	"encoding/json"
	"strings"
	"time"

	"moa/core/providers"
	"moa/proto"
)

// statusPayload is the part of claude's statusLine JSON moa uses.
type statusPayload struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Model          struct {
		DisplayName string `json:"display_name"`
	} `json:"model"`
	ContextWindow struct {
		UsedPercentage float64 `json:"used_percentage"`
	} `json:"context_window"`
	RateLimits *struct {
		FiveHour *rateWindow `json:"five_hour"`
		SevenDay *rateWindow `json:"seven_day"`
	} `json:"rate_limits"`
}

type rateWindow struct {
	UsedPercentage float64 `json:"used_percentage"`
	ResetsAt       int64   `json:"resets_at"`
}

// UsageFromStatusline reads rate limits (only present for subscription
// accounts, and only after the first API response).
func (p *Provider) UsageFromStatusline(payload []byte) ([]proto.UsageWindow, bool) {
	var s statusPayload
	if json.Unmarshal(payload, &s) != nil || s.RateLimits == nil {
		return nil, false
	}
	var out []proto.UsageWindow
	add := func(name string, w *rateWindow) {
		if w == nil {
			return
		}
		uw := proto.UsageWindow{Group: "Claude", Name: name, Pct: w.UsedPercentage, Kind: "used"}
		if w.ResetsAt > 0 {
			uw.ResetsAt = time.Unix(w.ResetsAt, 0).UTC().Format(time.RFC3339)
		}
		out = append(out, uw)
	}
	add("5 jam", s.RateLimits.FiveHour)
	add("Mingguan", s.RateLimits.SevenDay)
	return out, len(out) > 0
}

// StatusLineText is what moa_daemon statusline prints inside claude's TUI.
func StatusLineText(payload []byte) string {
	var s statusPayload
	if json.Unmarshal(payload, &s) != nil {
		return ""
	}
	parts := []string{}
	if s.Model.DisplayName != "" {
		parts = append(parts, s.Model.DisplayName)
	}
	if s.ContextWindow.UsedPercentage > 0 {
		parts = append(parts, "konteks "+itoa(int(s.ContextWindow.UsedPercentage+0.5))+"%")
	}
	if s.RateLimits != nil && s.RateLimits.FiveHour != nil {
		parts = append(parts, "5 jam "+itoa(int(s.RateLimits.FiveHour.UsedPercentage+0.5))+"%")
	}
	return strings.Join(parts, " · ")
}

// SessionFromHook reads SessionStart (and any hook carrying session info).
func (p *Provider) SessionFromHook(payload []byte) (providers.SessionInfo, bool) {
	var h struct {
		HookEventName  string `json:"hook_event_name"`
		SessionID      string `json:"session_id"`
		TranscriptPath string `json:"transcript_path"`
	}
	if json.Unmarshal(payload, &h) != nil || h.SessionID == "" {
		return providers.SessionInfo{}, false
	}
	return providers.SessionInfo{AgentSessionID: h.SessionID, TranscriptPath: h.TranscriptPath}, true
}

// NeedsInputFromHook: a Notification about permission means claude is
// blocked on the user; a new prompt or end of turn clears that.
func (p *Provider) NeedsInputFromHook(payload []byte) (bool, bool) {
	var h struct {
		HookEventName    string `json:"hook_event_name"`
		Message          string `json:"message"`
		NotificationType string `json:"notification_type"`
	}
	if json.Unmarshal(payload, &h) != nil {
		return false, false
	}
	switch h.HookEventName {
	case "Notification":
		if h.NotificationType == "idle_prompt" || strings.Contains(strings.ToLower(h.Message), "waiting for your input") {
			return false, false
		}
		return true, true
	case "UserPromptSubmit", "Stop", "SessionStart":
		return false, true
	}
	return false, false
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
