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
	// Questions is set when the agent asks a form: several questions at
	// once, or one taking several picks. Options and AllowText are then
	// unused; the form is answered whole, with PromptAnswer.Answers.
	Questions []PromptQuestion `json:"questions,omitempty"`
}

// PromptQuestion is one question of a form.
type PromptQuestion struct {
	Header    string         `json:"header,omitempty"` // a short name for it, such as "Color"
	Title     string         `json:"title"`
	Options   []PromptOption `json:"options"`
	Multiple  bool           `json:"multiple,omitempty"` // several options may be picked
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
	// Answers answers a form: per question, in order, the labels of the
	// options picked and any typed answer.
	Answers [][]string `json:"answers,omitempty"`
}

// PromptsUpdate is pushed as event "prompts.update" with the full open set.
type PromptsUpdate struct {
	SessionID string   `json:"sessionId"`
	Prompts   []Prompt `json:"prompts"`
	// NeedsInput is set when the agent is waiting but the request has no
	// structure we can render (UI shows the generic popup).
	NeedsInput bool `json:"needsInput"`
}
