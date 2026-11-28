// Package attachments stores files the user attaches in the chat bar
// under ~/.moa/state/attachments (never in a project folder).
package attachments

import (
	"log/slog"

	"moa/core/home"
	"moa/daemon/rpc"
)

type Module struct {
	paths home.Paths
	log   *slog.Logger
}

func New(paths home.Paths, log *slog.Logger) *Module {
	return &Module{paths: paths, log: log}
}

func (m *Module) Name() string { return "attachments" }

// Register is filled in by the feature's implementation.
func (m *Module) Register(r *rpc.Router) {}
