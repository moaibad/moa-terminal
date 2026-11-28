package proto

// CommandsList asks for the slash commands a session's agent offers.
type CommandsList struct {
	SessionID string `json:"sessionId"`
}

type CommandOption struct {
	Name        string `json:"name"` // without the leading "/"
	Description string `json:"description,omitempty"`
	Source      string `json:"source,omitempty"` // "built-in", "user", "project", "plugin"...
}

// FilesList asks for files in a session's project folder matching Query.
type FilesList struct {
	SessionID string `json:"sessionId"`
	Query     string `json:"query,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}

type FileEntry struct {
	Path string `json:"path"` // relative to the project folder, forward slashes
	Dir  bool   `json:"dir,omitempty"`
}
