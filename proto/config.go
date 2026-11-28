package proto

type Project struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Path    string `json:"path"`              // as written in config
	Dir     string `json:"dir"`               // resolved absolute folder
	Missing bool   `json:"missing"`           // folder does not exist
	Scratch bool   `json:"scratch,omitempty"` // built-in "No project" entry
}

type Profile struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Provider        string `json:"provider"`
	SkipPermissions bool   `json:"skipPermissions"`
	// Capabilities the provider implements, so the UI can hide what's missing.
	Capabilities ProfileCapabilities `json:"capabilities"`
	// Permissions are the modes a session can start in: the default first,
	// the one skipPermissions uses last. Bypass ones need SkipPermissions.
	Permissions []PermissionOption `json:"permissions,omitempty"`
}

type ProfileCapabilities struct {
	History       bool `json:"history"`
	HistoryDelete bool `json:"historyDelete"`
	HistoryRename bool `json:"historyRename"`
	Usage         bool `json:"usage"`
	Transcript    bool `json:"transcript"`
	Prompts       bool `json:"prompts"`
	Models        bool `json:"models"`                // model/effort can be picked at launch
	Permissions   bool `json:"permissions,omitempty"` // a permission mode can be picked at launch
	Commands      bool `json:"commands,omitempty"`    // slash commands can be listed
	// TranscriptBeta: the chat view is rebuilt from a source that lags or
	// misses parts of the conversation (agy's ACP load, opencode's API), so
	// new tabs open in the terminal and the chat is labelled beta.
	TranscriptBeta bool `json:"transcriptBeta,omitempty"`
}

type UISettings struct {
	DefaultView string `json:"defaultView"` // "chat" | "terminal"
}

type TerminalSettings struct {
	FontFamily string `json:"fontFamily"`
	FontSize   int    `json:"fontSize"`
	Scrollback int    `json:"scrollback"`
}

type ConfigSnapshot struct {
	Projects []Project        `json:"projects"`
	Profiles []Profile        `json:"profiles"`
	UI       UISettings       `json:"ui"`
	Terminal TerminalSettings `json:"terminal"`
	Errors   []string         `json:"errors"`
	Paths    ConfigPaths      `json:"paths"`
}

type ConfigPaths struct {
	Root   string `json:"root"`
	Config string `json:"config"`
}

// UIState is small UI memory persisted by the daemon (sidebar, last profile,
// theme).
type UIState struct {
	SidebarCollapsed bool   `json:"sidebarCollapsed"`
	LastProfileID    string `json:"lastProfileId"`
	// Theme is the id of the UI theme the user picked; empty means the default.
	Theme string `json:"theme,omitempty"`
}

// ConfigRemoveProject takes a project out of config.json (its folder is
// never touched). The window closes its tabs and deletes its conversations
// first, as the user chose.
type ConfigRemoveProject struct {
	ProjectID string `json:"projectId"`
}
