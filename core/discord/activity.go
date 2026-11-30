package discord

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"moa/proto"
)

// AgentState is what a session's agent is doing, as the presence says it.
type AgentState int

const (
	StateUnknown AgentState = iota // a plain terminal, or nothing to go by
	StateIdle
	StateWorking
	StateWaiting // a question or permission prompt waits on the user
)

func (s AgentState) label() string {
	switch s {
	case StateIdle:
		return "Idle"
	case StateWorking:
		return "Working"
	case StateWaiting:
		return "Waiting for you"
	}
	return ""
}

// Tab is a running session as the presence sees it.
type Tab struct {
	ID         string
	ProjectID  string
	Project    string // the project's name
	Name       string // the conversation's title, once known
	Provider   string
	Model      string
	Started    time.Time
	LastOutput time.Time
	State      AgentState
}

// Show levels of proto.DiscordSettings.
const (
	ShowProject = "project"
	ShowTitle   = "title"
	ShowNone    = "none"
	ShowCustom  = "custom"
)

// Choices of proto.DiscordSettings' ModelIn, HarnessIn, Provider and
// Sessions; "" is the default of each (the tooltip, the session's own, the
// real number).
const (
	InStatus       = "status" // ModelIn, HarnessIn: in the status line
	Hidden         = "hidden" // HarnessIn: named nowhere
	ModelInStatus  = InStatus
	ProviderNone   = "none"
	SessionsFixed  = "fixed"
	SessionsHidden = "hidden"
	maxSessions    = 999
	maxOffset      = 999 * 60 // minutes
)

// Discord's limits: longer text, or text under two characters, makes it
// reject the whole activity.
const (
	maxText        = 128
	maxButtonLabel = 32
	maxButtonURL   = 512
	maxButtons     = 2
)

var providerNames = map[string]string{
	"claude":   "Claude Code",
	"opencode": "OpenCode",
	"agy":      "Antigravity",
	"shell":    "Terminal",
}

// assetKeys are the provider images uploaded to moa's Discord application.
var assetKeys = map[string]string{
	"claude":   "claude",
	"opencode": "opencode",
	"agy":      "agy",
	"shell":    "terminal",
}

// Build is the presence for the running tabs, nil when there is none. It
// names the tab the window shows (focus), else the one that printed last.
func Build(tabs []Tab, focus string, s proto.DiscordSettings) *proto.DiscordPreview {
	if len(tabs) == 0 {
		return nil
	}
	pick := tabs[0]
	found := false
	for _, t := range tabs {
		if focus != "" && t.ID == focus {
			pick, found = t, true
			break
		}
	}
	if !found {
		for _, t := range tabs[1:] {
			if t.LastOutput.After(pick.LastOutput) || (t.LastOutput.Equal(pick.LastOutput) && t.Started.After(pick.Started)) {
				pick = t
			}
		}
	}

	start := pick.Started
	for _, t := range tabs {
		if !t.Started.IsZero() && (start.IsZero() || t.Started.Before(start)) {
			start = t.Started
		}
	}
	p := &proto.DiscordPreview{Details: clip(details(pick, s), maxText)}
	describe(p, overall(tabs), pick.Provider, pick.Model, len(tabs), start, s)
	return p
}

// BuildIdle is the presence while the window is open and no session runs,
// nil unless the user asked for one. Only what the user set can be said:
// there is no session to take a harness or model from.
func BuildIdle(since time.Time, s proto.DiscordSettings) *proto.DiscordPreview {
	if !s.ShowIdle || since.IsZero() {
		return nil
	}
	p := &proto.DiscordPreview{Details: "Using moa"}
	if t := clip(s.DetailsText, maxText); s.Show == ShowCustom && t != "" {
		p.Details = t
	}
	describe(p, StateIdle, "", "", 0, since, s)
	return p
}

// describe fills the status line, timer, logo and buttons, with the user's
// replacements for the harness and model applied.
func describe(p *proto.DiscordPreview, state AgentState, provider, model string, n int, start time.Time, s proto.DiscordSettings) {
	switch s.Provider {
	case "":
	case ProviderNone:
		// No logo, but the harness can still be named in the line.
	default:
		provider = s.Provider
	}
	harness := providerNames[provider]
	if s.HarnessName != "" {
		harness = s.HarnessName
	}
	if s.HarnessIn == Hidden {
		harness = ""
	}
	if s.ModelName != "" {
		model = s.ModelName
	}
	if s.HideModel {
		model = ""
	}

	var parts []string
	if !s.HideState {
		if l := state.label(); l != "" {
			parts = append(parts, l)
		}
	}
	if harness != "" && s.HarnessIn == InStatus {
		parts = append(parts, harness)
	}
	if model != "" && s.ModelIn == InStatus {
		parts = append(parts, model)
	}
	if count, ok := sessionCount(n, s); ok && count > 0 {
		if count == 1 {
			parts = append(parts, "1 session")
		} else {
			parts = append(parts, fmt.Sprintf("%d sessions", count))
		}
	}
	p.State = clip(strings.Join(parts, " · "), maxText)

	if !start.IsZero() {
		p.Start = start.Add(-time.Duration(s.ElapsedOffset) * time.Minute).Unix()
	}

	if _, ok := assetKeys[provider]; ok && s.Provider != ProviderNone {
		p.Provider = provider
		var tip []string
		if harness != "" {
			tip = append(tip, harness)
		}
		if model != "" && s.ModelIn != InStatus {
			tip = append(tip, model)
		}
		p.SmallText = clip(strings.Join(tip, " · "), maxText)
	}
	p.Buttons = buttons(s.Buttons)
}

// sessionCount is the number the status line says, if any: the user may
// set their own, or leave it out.
func sessionCount(real int, s proto.DiscordSettings) (int, bool) {
	switch s.Sessions {
	case SessionsHidden:
		return 0, false
	case SessionsFixed:
		if s.SessionCount >= 1 {
			return s.SessionCount, true
		}
	}
	return real, true
}

func details(t Tab, s proto.DiscordSettings) string {
	// The user's own words name no project, so the hidden list has nothing
	// to guard here.
	if t := clip(s.DetailsText, maxText); s.Show == ShowCustom && t != "" {
		return t
	}
	if slices.Contains(s.HiddenProjects, t.ProjectID) {
		return "Using moa"
	}
	switch s.Show {
	case ShowNone:
		return "Using moa"
	case ShowTitle:
		// A one-character title is too short for Discord.
		if n := strings.TrimSpace(t.Name); utf8.RuneCountInString(n) >= 2 {
			return n
		}
	}
	if t.Project == "" {
		return "Using moa"
	}
	return "Working on " + t.Project
}

// overall is the state that matters most across the tabs: one waiting on
// the user beats one working, which beats idle ones.
func overall(tabs []Tab) AgentState {
	best := StateUnknown
	for _, t := range tabs {
		if rank(t.State) > rank(best) {
			best = t.State
		}
	}
	return best
}

func rank(s AgentState) int {
	switch s {
	case StateWaiting:
		return 3
	case StateWorking:
		return 2
	case StateIdle:
		return 1
	}
	return 0
}

func buttons(in []proto.DiscordButton) []proto.DiscordButton {
	var out []proto.DiscordButton
	for _, b := range in {
		label, url := strings.TrimSpace(b.Label), strings.TrimSpace(b.URL)
		if label == "" || !ValidURL(url) {
			continue
		}
		out = append(out, proto.DiscordButton{Label: truncate(label, maxButtonLabel), URL: url})
		if len(out) == maxButtons {
			break
		}
	}
	return out
}

// ValidURL is a link Discord accepts on a button.
func ValidURL(u string) bool {
	return len(u) <= maxButtonURL && (strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://")) && len(u) > len("https://")
}

// clip fits text into Discord's 2..max characters, "" when too short.
func clip(s string, max int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) < 2 {
		return ""
	}
	return truncate(s, max)
}

func truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:max-1])) + "…"
}

// Activity is Discord's SET_ACTIVITY payload.
type Activity struct {
	Type       int                   `json:"type"` // 0: "Playing moa"
	Details    string                `json:"details,omitempty"`
	State      string                `json:"state,omitempty"`
	Timestamps *activityTimes        `json:"timestamps,omitempty"`
	Assets     activityAssets        `json:"assets"`
	Buttons    []proto.DiscordButton `json:"buttons,omitempty"`
}

type activityTimes struct {
	Start int64 `json:"start"`
}

type activityAssets struct {
	LargeImage string `json:"large_image"`
	LargeText  string `json:"large_text,omitempty"`
	SmallImage string `json:"small_image,omitempty"`
	SmallText  string `json:"small_text,omitempty"`
}

func toActivity(p *proto.DiscordPreview) *Activity {
	if p == nil {
		return nil
	}
	a := &Activity{
		Details: p.Details,
		State:   p.State,
		Assets:  activityAssets{LargeImage: "moa", LargeText: "moa", SmallImage: assetKeys[p.Provider], SmallText: p.SmallText},
		Buttons: p.Buttons,
	}
	if p.Start > 0 {
		a.Timestamps = &activityTimes{Start: p.Start}
	}
	return a
}
