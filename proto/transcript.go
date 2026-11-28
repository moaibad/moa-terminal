package proto

// Message is the provider-neutral chat model every provider maps into.
type Message struct {
	ID     string  `json:"id"`
	Role   string  `json:"role"` // "user" | "assistant" | "system"
	Time   string  `json:"time,omitempty"`
	Blocks []Block `json:"blocks"`
}

type Block struct {
	Kind string     `json:"kind"` // "text" | "thinking" | "tool"
	Text string     `json:"text,omitempty"`
	Tool *ToolBlock `json:"tool,omitempty"`
}

type ToolBlock struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Title  string `json:"title"`
	Input  string `json:"input,omitempty"`  // truncated, human-readable
	Output string `json:"output,omitempty"` // truncated
	Status string `json:"status"`           // "running" | "done" | "error"
	Diff   *Diff  `json:"diff,omitempty"`
}

type Diff struct {
	File string `json:"file"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

type TranscriptSubscribe struct {
	SessionID string `json:"sessionId"`
}

// TranscriptUpdate is pushed as event "transcript.update". When Reset is true
// the client replaces everything; otherwise Upserts replace by ID / append.
type TranscriptUpdate struct {
	SessionID string    `json:"sessionId"`
	Reset     bool      `json:"reset"`
	Upserts   []Message `json:"upserts"`
	Ready     bool      `json:"ready"` // false while the agent session id is unknown
	Busy      bool      `json:"busy"`  // agent is producing output right now
}
