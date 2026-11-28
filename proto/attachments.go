package proto

// AttachmentPut stores a file the user attached (pasted image, picked
// file) under ~/.moa, never in the project folder.
type AttachmentPut struct {
	SessionID string `json:"sessionId"`
	Name      string `json:"name"`
	Data      string `json:"data"` // base64
}

type AttachmentReply struct {
	Path string `json:"path"` // absolute path the agent can read
}
