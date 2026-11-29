package proto

// ModelsList asks for the models (and effort levels) a profile can launch with.
type ModelsList struct {
	ProfileID string `json:"profileId"`
}

type ModelOption struct {
	ID   string `json:"id"`   // passed to the agent's --model
	Name string `json:"name"` // shown in the picker
	// Efforts this model takes; empty: it has no effort setting. Overrides
	// ModelsReply.Efforts when the reply sets PerModelEfforts.
	Efforts []string `json:"efforts,omitempty"`
}

// PermissionOption is a permission mode a session can start in.
type PermissionOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Note string `json:"note,omitempty"`
	// Bypass: runs without asking; offered only when the profile allows
	// skipping permissions.
	Bypass bool `json:"bypass,omitempty"`
}

type ModelsReply struct {
	ProfileID string        `json:"profileId"`
	Models    []ModelOption `json:"models"`
	Efforts   []string      `json:"efforts"` // empty: the agent has no effort setting
	// ResumeKeepsModel: resuming a conversation ignores --model (opencode),
	// so only the agent's own picker switches a started one.
	ResumeKeepsModel bool `json:"resumeKeepsModel,omitempty"`
	// SwitchesInPlace: a running session's model can be switched without a
	// restart (session.switchModel), which a started opencode conversation
	// needs since it keeps its model on resume.
	SwitchesInPlace bool `json:"switchesInPlace,omitempty"`
	// PerModelEfforts: each ModelOption lists its own efforts.
	PerModelEfforts bool `json:"perModelEfforts,omitempty"`
	// Permissions are the modes a session can start in, default first.
	Permissions []PermissionOption `json:"permissions,omitempty"`
}
