// Package files lists files in a session's project folder (read-only), for
// the chat bar's "@" menu.
package files

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"moa/core/sessions"
	"moa/daemon/rpc"
	"moa/proto"
)

const (
	cacheFor     = 30 * time.Second
	defaultLimit = 50
	maxLimit     = 500
)

type listing struct {
	at      time.Time
	entries []proto.FileEntry
}

type Module struct {
	sess *sessions.Manager
	log  *slog.Logger

	mu    sync.Mutex
	cache map[string]listing // by project folder
	// listMu keeps one listing per folder at a time: menu keystrokes
	// arrive faster than a big walk finishes.
	listMu map[string]*sync.Mutex
}

func New(sess *sessions.Manager, log *slog.Logger) *Module {
	return &Module{sess: sess, log: log, cache: map[string]listing{}, listMu: map[string]*sync.Mutex{}}
}

func (m *Module) Name() string { return "files" }

func (m *Module) Register(r *rpc.Router) {
	r.Handle("files.list", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.FilesList](data)
		if err != nil {
			return nil, err
		}
		s, ok := m.sess.Get(req.SessionID)
		if !ok {
			return nil, fmt.Errorf("session %q not found", req.SessionID)
		}
		dir := s.Ref().ProjectDir
		if dir == "" {
			return []proto.FileEntry{}, nil
		}
		limit := req.Limit
		if limit <= 0 {
			limit = defaultLimit
		}
		limit = min(limit, maxLimit)
		return Rank(m.entries(ctx, dir), req.Query, limit), nil
	})
}

func (m *Module) entries(ctx context.Context, dir string) []proto.FileEntry {
	m.mu.Lock()
	lm := m.listMu[dir]
	if lm == nil {
		lm = &sync.Mutex{}
		m.listMu[dir] = lm
	}
	m.mu.Unlock()

	lm.Lock()
	defer lm.Unlock()
	m.mu.Lock()
	c, ok := m.cache[dir]
	m.mu.Unlock()
	if ok && time.Since(c.at) < cacheFor {
		return c.entries
	}
	entries, how := List(ctx, dir)
	m.log.Debug("files.list", "dir", dir, "via", how, "entries", len(entries))
	m.mu.Lock()
	m.cache[dir] = listing{at: time.Now(), entries: entries}
	m.mu.Unlock()
	return entries
}
