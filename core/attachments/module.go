// Package attachments stores files the user attaches in the chat bar
// under ~/.moa/state/attachments (never in a project folder). The agent CLIs
// can't take file bytes through a terminal, so the message carries the
// stored file's absolute path and the agent reads it from there.
package attachments

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"

	"moa/core/home"
	"moa/daemon/rpc"
	"moa/proto"
)

type Module struct {
	store Store
	log   *slog.Logger
}

// New prepares the folder at daemon start: sessions get it as --add-dir,
// which must exist, and attachments past MaxAge are removed.
func New(paths home.Paths, log *slog.Logger) *Module {
	m := &Module{store: Store{Dir: paths.Attachments()}, log: log}
	if err := os.MkdirAll(m.store.Dir, 0o755); err != nil {
		log.Warn("attachments folder", "dir", m.store.Dir, "err", err)
	}
	if err := m.store.Cleanup(); err != nil {
		log.Warn("attachments cleanup", "err", err)
	}
	return m
}

func (m *Module) Name() string { return "attachments" }

func (m *Module) Register(r *rpc.Router) {
	r.Handle("attachments.put", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.AttachmentPut](data)
		if err != nil {
			return nil, err
		}
		p, err := m.store.Put(req.Name, req.Data)
		if err != nil {
			return nil, err
		}
		m.log.Info("attachment stored", "session", req.SessionID, "path", p)
		return proto.AttachmentReply{Path: p}, nil
	})
}
