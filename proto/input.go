package proto

// InputText sends chat-bar text to a session. The provider decides the
// encoding (bracketed paste + Enter for TUIs).
type InputText struct {
	SessionID string `json:"sessionId"`
	Text      string `json:"text"`
}

// InputKeys sends named keys: up, down, left, right, enter, esc, tab,
// space, backspace, ctrl+c, or a single digit "1".."9".
type InputKeys struct {
	SessionID string   `json:"sessionId"`
	Keys      []string `json:"keys"`
}
