// Package browser relays an agent's `moa_daemon browser …` command to the
// Browser pane. The pane is a native web view inside moa's window, so only the
// window can act on it: browser.act (from the command) is broadcast as a
// browser.request event, and the window's browser.reply answers it.
package browser

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"moa/daemon/rpc"
	"moa/proto"
)

// DefaultTimeout bounds how long a command waits for the window. A page load
// or a screenshot fits well inside it; a window that never answers must not
// leave the agent hanging.
const DefaultTimeout = 30 * time.Second

// ErrNoWindow is what the agent reads when nothing can act on the pane.
var ErrNoWindow = errors.New("moa's window didn't answer: the Browser needs moa's window open")

// Bus is the part of the router the module needs; tests replace it.
type Bus interface {
	Broadcast(typ string, data any)
	ConnCount() int
}

type Module struct {
	exists  func(sessionID string) bool
	log     *slog.Logger
	bus     Bus
	timeout time.Duration

	mu      sync.Mutex
	pending map[string]chan proto.BrowserReply
}

// New takes a session lookup rather than the sessions manager so the module
// stays independent of it (and testable without spawning agents).
func New(exists func(sessionID string) bool, log *slog.Logger) *Module {
	return &Module{exists: exists, log: log, timeout: DefaultTimeout, pending: map[string]chan proto.BrowserReply{}}
}

func (m *Module) Name() string { return "browser" }

func (m *Module) Register(r *rpc.Router) {
	if m.bus == nil {
		m.bus = r
	}
	r.Handle("browser.act", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.BrowserAct](data)
		if err != nil {
			return nil, err
		}
		var done <-chan struct{}
		if c != nil {
			done = c.Done()
		}
		return m.act(ctx, done, req)
	})
	r.Handle("browser.reply", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		rep, err := rpc.Decode[proto.BrowserReply](data)
		if err != nil {
			return nil, err
		}
		m.reply(rep)
		return struct{}{}, nil
	})
}

// act sends one request to the window and waits for its reply. callerGone
// closes when the command's connection does, so an agent that gave up (or
// was killed) leaves nothing pending.
func (m *Module) act(ctx context.Context, callerGone <-chan struct{}, req proto.BrowserAct) (*proto.BrowserActReply, error) {
	if req.SessionID == "" {
		return nil, errors.New("no session: run it inside a moa tab or pass --session ID")
	}
	if m.exists != nil && !m.exists(req.SessionID) {
		return nil, errors.New("unknown session " + req.SessionID)
	}
	if err := Validate(req.Action, req.Args); err != nil {
		return nil, err
	}
	// The caller's own connection is one of the attached ones: someone else
	// (the window) must be there too, or nobody will ever answer.
	if m.bus.ConnCount() < 2 {
		return nil, ErrNoWindow
	}

	id := newID()
	ch := make(chan proto.BrowserReply, 1)
	m.mu.Lock()
	m.pending[id] = ch
	m.mu.Unlock()
	defer m.forget(id)

	m.log.Debug("browser act", "session", req.SessionID, "action", req.Action, "id", id)
	m.bus.Broadcast("browser.request", proto.BrowserRequest{ID: id, BrowserAct: req})

	t := time.NewTimer(m.timeout)
	defer t.Stop()
	select {
	case rep := <-ch:
		if rep.Error != "" {
			return nil, errors.New(rep.Error)
		}
		out := rep.BrowserActReply
		return &out, nil
	case <-t.C:
		return nil, ErrNoWindow
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-callerGone:
		return nil, errors.New("the command's connection closed")
	}
}

// reply resolves a pending act. Removing it here makes the first reply the
// only one that counts; unknown or late ids find nothing and are dropped.
func (m *Module) reply(rep proto.BrowserReply) {
	m.mu.Lock()
	ch, ok := m.pending[rep.ID]
	delete(m.pending, rep.ID)
	m.mu.Unlock()
	if ok {
		ch <- rep // buffered and sent once: never blocks
	}
}

func (m *Module) forget(id string) {
	m.mu.Lock()
	delete(m.pending, id)
	m.mu.Unlock()
}

func (m *Module) pendingCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.pending)
}

func newID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
