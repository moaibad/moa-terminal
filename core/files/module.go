// Package files reads and changes the files of a session's project folder:
// one flat ranked list for the chat bar's "@" menu, and a directory at a
// time, with git's word on each entry, for the Folder panel's Files tab.
package files

import (
	"context"
	"encoding/json"
	"errors"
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
	// statusFor is short because the panel polls while it shows and the
	// agent keeps changing the folder, but not zero: opening a tree asks
	// for several directories at once and they share one git call.
	statusFor = 2 * time.Second
)

type listing struct {
	at      time.Time
	entries []proto.FileEntry
}

type statusAt struct {
	at time.Time
	st *Status
}

type Module struct {
	sess *sessions.Manager
	log  *slog.Logger

	mu    sync.Mutex
	cache map[string]listing // by project folder
	// listMu keeps one listing per folder at a time: menu keystrokes
	// arrive faster than a big walk finishes.
	listMu map[string]*sync.Mutex

	statusMu sync.Mutex
	status   map[string]statusAt // by project folder
}

func New(sess *sessions.Manager, log *slog.Logger) *Module {
	return &Module{sess: sess, log: log, cache: map[string]listing{}, listMu: map[string]*sync.Mutex{}, status: map[string]statusAt{}}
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

	r.Handle(proto.MethodFilesDir, func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.FilesDir](data)
		if err != nil {
			return nil, err
		}
		dir, err := m.dirOf(req.SessionID)
		if err != nil {
			return nil, err
		}
		return Dir(dir, req.Path, m.gitStatus(ctx, dir))
	})

	r.Handle(proto.MethodFilesRead, func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.FilesRead](data)
		if err != nil {
			return nil, err
		}
		dir, err := m.dirOf(req.SessionID)
		if err != nil {
			return nil, err
		}
		return Read(dir, req.Path, req.Unless)
	})

	r.Handle(proto.MethodFilesWrite, func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.FilesWrite](data)
		if err != nil {
			return nil, err
		}
		dir, err := m.dirOf(req.SessionID)
		if err != nil {
			return nil, err
		}
		out, err := Write(dir, req)
		if err == nil {
			m.touched(dir)
			m.log.Info("files.write", "dir", dir, "path", out.Path, "bytes", out.Size)
		}
		return out, err
	})

	r.Handle(proto.MethodFilesChange, func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.FilesChange](data)
		if err != nil {
			return nil, err
		}
		dir, err := m.dirOf(req.SessionID)
		if err != nil {
			return nil, err
		}
		out, err := Change(dir, req)
		if err == nil {
			m.touched(dir)
			m.log.Info("files.change", "dir", dir, "change", req.Change, "path", req.Path, "to", out.Path)
		}
		return out, err
	})

	r.Handle(proto.MethodFilesStat, func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.FilesStat](data)
		if err != nil {
			return nil, err
		}
		dir, err := m.dirOf(req.SessionID)
		if err != nil {
			return nil, err
		}
		return Stat(dir, req.Path)
	})
}

// dirOf is the session's project folder, or why there is none to read.
func (m *Module) dirOf(id string) (string, error) {
	s, ok := m.sess.Get(id)
	if !ok {
		return "", fmt.Errorf("session %q not found", id)
	}
	dir := s.Ref().ProjectDir
	if dir == "" {
		return "", errors.New("this session has no project folder")
	}
	return dir, nil
}

// gitStatus is what git says about the folder, asked at most every
// statusFor. One answer serves every directory of one tree opening.
func (m *Module) gitStatus(ctx context.Context, dir string) *Status {
	m.statusMu.Lock()
	defer m.statusMu.Unlock()
	if c, ok := m.status[dir]; ok && time.Since(c.at) < statusFor {
		return c.st
	}
	st := ReadStatus(ctx, dir)
	m.status[dir] = statusAt{at: time.Now(), st: st}
	return st
}

// touched forgets what was cached for the folder: a file just made or
// renamed must show in the "@" menu and carry its new git letter, not
// wait out the listing's half minute.
func (m *Module) touched(dir string) {
	m.mu.Lock()
	delete(m.cache, dir)
	m.mu.Unlock()
	m.statusMu.Lock()
	delete(m.status, dir)
	m.statusMu.Unlock()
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
