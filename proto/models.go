package proto

// ModelsList asks for the models (and effort levels) a profile can launch with.
type ModelsList struct {
	ProfileID string `json:"profileId"`
}

type ModelOption struct {
	ID   string `json:"id"`   // passed to the agent's --model
	Name string `json:"name"` // shown in the picker
}

type ModelsReply struct {
	ProfileID string        `json:"profileId"`
	Models    []ModelOption `json:"models"`
	Efforts   []string      `json:"efforts"` // empty: the agent has no effort setting
	// ResumeKeepsModel: resuming a conversation ignores --model (opencode),
	// so only the agent's own picker switches a started one.
	ResumeKeepsModel bool `json:"resumeKeepsModel,omitempty"`
}
