package proto

// Message is the provider-neutral chat model every provider maps into.
type Message struct {
	ID     string  `json:"id"`
	Role   string  `json:"role"` // "user" | "assistant" | "system"
	Time   string  `json:"time,omitempty"`
	Blocks []Block `json:"blocks"`
	// Stats are this message's share of its turn's cost; the UI sums them
	// over the turn for a footer.
	Stats *MessageStats `json:"stats,omitempty"`
}

type Block struct {
	Kind string     `json:"kind"` // "text" | "thinking" | "tool" | "notice" | "image" | "todos" | "shell"
	Text string     `json:"text,omitempty"`
	Tool *ToolBlock `json:"tool,omitempty"`
	// Detail is secondary text: a notice's collapsible body, a shell
	// command's output.
	Detail string `json:"detail,omitempty"`
	// Level styles a notice: "info" | "faint" | "error".
	Level string     `json:"level,omitempty"`
	Image *ImageRef  `json:"image,omitempty"`
	Todos []TodoItem `json:"todos,omitempty"`
}

type ToolBlock struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title"`
	// Detail is what the call is about on its own — a path, a command, a
	// pattern — without the verb Title carries. The chat's row shows it in
	// the code font after the verb it derives from Name, so a run of calls
	// reads as one column of paths. Empty means the row falls back to Title.
	Detail string `json:"detail,omitempty"`
	// Note is quiet words after Detail: a Bash call's description, which
	// says why the command runs where Detail says what it is.
	Note   string `json:"note,omitempty"`
	Input  string `json:"input,omitempty"`  // truncated, human-readable
	Output string `json:"output,omitempty"` // truncated
	Status string `json:"status"`           // "running" | "done" | "error"
	Diff   *Diff  `json:"diff,omitempty"`
	// Format "markdown" means Output is the agent's own prose (a subagent's
	// report), shown rendered rather than raw.
	Format string `json:"format,omitempty"`
	// Plan is markdown the tool presents (claude's ExitPlanMode).
	Plan   string     `json:"plan,omitempty"`
	Todos  []TodoItem `json:"todos,omitempty"`
	Images []ImageRef `json:"images,omitempty"` // images in the result
}

type Diff struct {
	File string `json:"file"`
	Old  string `json:"old"`
	New  string `json:"new"`
	// Hunks, when known, replace Old/New in the view. A start of 0 means the
	// line numbers are unknown.
	Hunks     []DiffHunk `json:"hunks,omitempty"`
	Truncated bool       `json:"truncated,omitempty"` // hunks were cut to keep the payload small
}

// DiffHunk lines start with ' ' (context), '-' (removed) or '+' (added).
type DiffHunk struct {
	OldStart int      `json:"oldStart"`
	NewStart int      `json:"newStart"`
	Lines    []string `json:"lines"`
}

type TodoItem struct {
	Text   string `json:"text"`
	Status string `json:"status"` // "pending" | "in_progress" | "completed"
}

// ImageRef names an image the UI fetches on demand with "transcript.image",
// so snapshots never carry image data.
type ImageRef struct {
	ID   string `json:"id"`
	Mime string `json:"mime,omitempty"`
	Size int    `json:"size,omitempty"` // bytes, approximate
}

type MessageStats struct {
	DurationMs   int64   `json:"durationMs,omitempty"`
	InputTokens  int64   `json:"inputTokens,omitempty"`
	OutputTokens int64   `json:"outputTokens,omitempty"`
	Cost         float64 `json:"cost,omitempty"` // USD
}

type TranscriptSubscribe struct {
	SessionID string `json:"sessionId"`
}

// TranscriptImageRequest is "transcript.image": one image of a session's
// conversation, by the ImageRef.ID a block carried.
type TranscriptImageRequest struct {
	SessionID string `json:"sessionId"`
	ImageID   string `json:"imageId"`
}

type TranscriptImage struct {
	Mime string `json:"mime"`
	Data string `json:"data"` // base64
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
