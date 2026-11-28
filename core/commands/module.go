// Package commands lists the slash commands a session's agent offers, for
// the chat bar's "/" menu.
package commands

import (
	"log/slog"

	"moa/core/sessions"
	"moa/daemon/rpc"
)

type Module struct {
	sess *sessions.Manager
	log  *slog.Logger
}

func New(sess *sessions.Manager, log *slog.Logger) *Module {
	return &Module{sess: sess, log: log}
}

func (m *Module) Name() string { return "commands" }

// Register is filled in by the feature's implementation.
func (m *Module) Register(r *rpc.Router) {}
