package proto

// PortsList asks which TCP ports a session's processes listen on (its dev
// server, for the Browser pane). The agent or shell and everything it
// started count; listening on a loopback or any address both do.
type PortsList struct {
	SessionID string `json:"sessionId"`
}

// ListeningPort is one port a session's process listens on.
type ListeningPort struct {
	Port    int    `json:"port"`
	PID     int    `json:"pid"`
	Process string `json:"process,omitempty"` // executable name, e.g. "node.exe"
	Address string `json:"address,omitempty"` // "127.0.0.1", "0.0.0.0", "::1", "::"
}
