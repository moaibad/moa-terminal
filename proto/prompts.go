package proto

// Prompt is a structured "the agent needs an answer" request.
type Prompt struct {
	ID        string         `json:"id"`
	SessionID string         `json:"sessionId"`
	Kind      string         `json:"kind"` // "question" | "permission" | "plan" | "generic"
	Title     string         `json:"title"`
	Body      string         `json:"body,omitempty"`
	Options   []PromptOption `json:"options"`
	AllowText bool           `json:"allowText"`
}

type PromptOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Hint  string `json:"hint,omitempty"`
}

type PromptAnswer struct {
	SessionID string `json:"sessionId"`
	PromptID  string `json:"promptId"`
	OptionID  string `json:"optionId,omitempty"`
	Text      string `json:"text,omitempty"`
}

// PromptsUpdate is pushed as event "prompts.update" with the full open set.
type PromptsUpdate struct {
	SessionID string   `json:"sessionId"`
	Prompts   []Prompt `json:"prompts"`
	// NeedsInput is set when the agent is waiting but the request has no
	// structure we can render (UI shows the generic popup).
	NeedsInput bool `json:"needsInput"`
}
