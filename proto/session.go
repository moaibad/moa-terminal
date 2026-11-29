package proto

type SessionMode string

const (
	ModeNew      SessionMode = "new"
	ModeContinue SessionMode = "continue"
	ModeResume   SessionMode = "resume"
)

type SessionState string

const (
	StateRunning SessionState = "running"
	StateExited  SessionState = "exited"
)

type Session struct {
	ID             string       `json:"id"`
	ProjectID      string       `json:"projectId"`
	ProfileID      string       `json:"profileId"`
	Provider       string       `json:"provider"`
	Title          string       `json:"title"`          // "Project · Profile"
	Name           string       `json:"name,omitempty"` // the conversation's title, once known
	Mode           SessionMode  `json:"mode"`
	AgentSessionID string       `json:"agentSessionId"`
	State          SessionState `json:"state"`
	ExitCode       int          `json:"exitCode"`
	Error          string       `json:"error,omitempty"`
	CreatedAt      string       `json:"createdAt"`
	Model          string       `json:"model,omitempty"`      // requested at launch ("" = the agent's default)
	Effort         string       `json:"effort,omitempty"`     // requested at launch
	ModelName      string       `json:"modelName,omitempty"`  // what the agent reports it is using
	Permission     string       `json:"permission,omitempty"` // permission mode requested at launch ("" = the profile's default)
}

type SessionCreate struct {
	ProjectID string      `json:"projectId"`
	ProfileID string      `json:"profileId"`
	Mode      SessionMode `json:"mode"`
	ResumeID  string      `json:"resumeId,omitempty"`
	Model     string      `json:"model,omitempty"`
	Effort    string      `json:"effort,omitempty"`
	// Permission is a PermissionOption.ID ("" = the profile's default).
	Permission string `json:"permission,omitempty"`
}

type SessionCreateReply struct {
	Session     Session `json:"session"`
	AlreadyOpen bool    `json:"alreadyOpen"`
}

type SessionRef struct {
	ID string `json:"id"`
}

// SessionScreen asks for the last lines of a session's terminal as the
// daemon draws it (for checks and diagnostics; the window has its own).
type SessionScreen struct {
	ID    string `json:"id"`
	Lines int    `json:"lines,omitempty"`
}

type SessionScreenReply struct {
	Lines []string `json:"lines"`
	OK    bool     `json:"ok"` // false: the screen couldn't be read
}

// SessionSwitchModel switches a running session's model in place, through
// the agent's own model picker (ModelsReply.SwitchesInPlace).
type SessionSwitchModel struct {
	ID    string `json:"id"`
	Model string `json:"model"` // a ModelOption.ID
}

// StreamResize is the only JSON (text) frame a client sends on /ws/session.
type StreamResize struct {
	Type string `json:"type"` // "resize"
	Cols int    `json:"cols"`
	Rows int    `json:"rows"`
}
