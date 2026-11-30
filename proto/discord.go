package proto

// Discord presence: what moa shows on the user's Discord profile while
// sessions run. Settings live in state/discord.json, per machine.

// DiscordSettings is what the user chose in Settings → Discord presence.
type DiscordSettings struct {
	Enabled bool `json:"enabled"`
	// Show is how much a session reveals: "project" (its project's name),
	// "title" (its conversation's title), "custom" (DetailsText) or "none"
	// (just "Using moa").
	Show string `json:"show"`
	// DetailsText is the first line when Show is "custom".
	DetailsText string `json:"detailsText,omitempty"`
	// HideModel and HideState leave the model and the agent's state
	// ("Working", "Waiting for you") out. Negated so a missing field keeps
	// them on.
	HideModel bool `json:"hideModel,omitempty"`
	HideState bool `json:"hideState,omitempty"`
	// ModelIn is where the model shows: "" (the provider logo's tooltip,
	// seen on hover) or "status" (in the status line, always seen).
	ModelIn string `json:"modelIn,omitempty"`
	// Sessions is how many sessions the status line says: "" (the real
	// number), "fixed" (SessionCount) or "hidden".
	Sessions     string `json:"sessions,omitempty"`
	SessionCount int    `json:"sessionCount,omitempty"`
	// ElapsedOffset is minutes added to the "elapsed" timer, which starts
	// at the oldest running session.
	ElapsedOffset int `json:"elapsedOffset,omitempty"`
	// ModelName replaces the session's model ("" keeps it).
	ModelName string `json:"modelName,omitempty"`
	// Provider replaces the session's harness, for its logo and name: ""
	// keeps it; "claude", "opencode", "agy", "shell"; "none" shows no logo.
	Provider string `json:"provider,omitempty"`
	// HarnessName replaces the harness's name ("Claude Code"…; "" keeps it).
	HarnessName string `json:"harnessName,omitempty"`
	// HarnessIn is where that name shows: "" (the logo's tooltip, with the
	// model), "status" (in the status line too) or "hidden" (nowhere).
	HarnessIn string `json:"harnessIn,omitempty"`
	// ShowIdle keeps a presence while the window is open and no session
	// runs; its timer starts when the window opened.
	ShowIdle bool `json:"showIdle,omitempty"`
	// HiddenProjects are project ids whose sessions are never named.
	HiddenProjects []string        `json:"hiddenProjects"`
	Buttons        []DiscordButton `json:"buttons"`
}

// DiscordButton is a link on the presence; Discord shows at most two.
type DiscordButton struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// DiscordPreview is the presence as friends see it.
type DiscordPreview struct {
	Details   string          `json:"details,omitempty"`
	State     string          `json:"state,omitempty"`
	Provider  string          `json:"provider,omitempty"`  // the small image's provider, "" for none
	SmallText string          `json:"smallText,omitempty"` // the small image's tooltip
	Start     int64           `json:"start,omitempty"`     // unix seconds; the "elapsed" timer
	Buttons   []DiscordButton `json:"buttons,omitempty"`
}

// DiscordStatus is the connection to the Discord app. State is "off", "dev"
// (a dev daemon never connects), "connecting", "noDiscord" (the app is not
// running), "connected" or "error".
type DiscordStatus struct {
	State string `json:"state"`
	User  string `json:"user,omitempty"` // the account shown, once connected
	Error string `json:"error,omitempty"`
}

// DiscordSnapshot answers discord.get and discord.set and is pushed as
// event "discord.updated". Preview is nil while no session runs.
type DiscordSnapshot struct {
	Settings DiscordSettings `json:"settings"`
	Status   DiscordStatus   `json:"status"`
	Preview  *DiscordPreview `json:"preview"`
}

// DiscordFocus tells the daemon which tab the window shows ("" for none),
// so the presence follows it.
type DiscordFocus struct {
	SessionID string `json:"sessionId"`
}
