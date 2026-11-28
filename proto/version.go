// Package proto is the contract between the daemon and its clients (UI,
// hook/statusline subcommands). Rule: additive only. Never rename or remove a
// message type or field; add new ones and bump ProtocolVersion.
package proto

// ProtocolVersion is bumped whenever messages or fields are added.
const ProtocolVersion = 1

// Hello is exchanged once per control connection.
type Hello struct {
	ProtocolVersion int    `json:"protocolVersion"`
	Client          string `json:"client,omitempty"`
}

type HelloReply struct {
	ProtocolVersion int    `json:"protocolVersion"`
	DaemonVersion   string `json:"daemonVersion"`
	Dev             bool   `json:"dev"`
}

// DaemonInfo is what discovery (state/daemon.json) and EnsureDaemon expose.
type DaemonInfo struct {
	PID             int    `json:"pid"`
	Port            int    `json:"port"`
	Token           string `json:"token"`
	ProtocolVersion int    `json:"protocolVersion"`
	StartedAt       string `json:"startedAt"`
	Version         string `json:"version"`
}

// IngestEnvelope carries a hook/statusline payload from an agent CLI back to
// the daemon. Payload is the raw JSON the agent wrote to stdin.
type IngestEnvelope struct {
	MoaSessionID string `json:"moaSessionId"`
	Kind         string `json:"kind"` // "hook" | "statusline"
	Payload      []byte `json:"payload"`
}
