// Package transcript feeds the chat view: it reloads a session's
// conversation from its provider when the agent produces output and pushes
// only changed messages to subscribed windows.
package transcript

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"moa/core/providers"
	"moa/core/sessions"
	"moa/daemon/rpc"
	"moa/proto"
)

const (
	tick        = 400 * time.Millisecond
	fallback    = 3 * time.Second // reload even without output (e.g. file written later)
	minInterval = 700 * time.Millisecond
	busyWindow  = 1500 * time.Millisecond
	turnQuiet   = 15 * time.Second
	// busyRefresh bounds how stale a working agent's chat gets when its
	// provider only reloads after quiet output (each agy reload starts a
	// short-lived `agy acp`, so not much more often than this).
	busyRefresh = 10 * time.Second
	// A conversation changes only when something writes to it, and that
	// writing is output: once a session has been silent for idleAfter, the
	// reload that happens anyway settles to idleEvery. Output still brings
	// the chat back within minInterval, so nothing is slower to arrive --
	// this only stops an open tab rebuilding its whole snapshot every
	// fallback for as long as it is left alone.
	idleAfter = 30 * time.Second
	idleEvery = 15 * time.Second
)

type Module struct {
	sessions *sessions.Manager
	log      *slog.Logger

	mu       sync.Mutex
	watchers map[string]*watcher // by session id
	// closers marks the (connection, session) pairs whose close hook is
	// registered: the UI resubscribes to heal a stale chat, and each
	// resubscribe used to add one more hook to the connection.
	closers map[closeKey]bool
}

type closeKey struct {
	c  *rpc.Conn
	id string
}

func New(s *sessions.Manager, log *slog.Logger) *Module {
	return &Module{sessions: s, log: log, watchers: map[string]*watcher{}, closers: map[closeKey]bool{}}
}

func (m *Module) Name() string { return "transcript" }

type subKey struct{}

func (m *Module) Register(r *rpc.Router) {
	m.registerImages(r)
	r.Handle("transcript.subscribe", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.TranscriptSubscribe](data)
		if err != nil {
			return nil, err
		}
		return nil, m.subscribe(c, req.SessionID)
	})
	r.Handle("transcript.unsubscribe", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.TranscriptSubscribe](data)
		if err != nil {
			return nil, err
		}
		m.unsubscribe(c, req.SessionID)
		return nil, nil
	})
}

func (m *Module) subscribe(c *rpc.Conn, id string) error {
	s, ok := m.sessions.Get(id)
	if !ok {
		return fmt.Errorf("session not found")
	}
	tp, ok := s.Provider().(providers.TranscriptProvider)
	if !ok {
		return fmt.Errorf("chat view is not supported for this provider yet")
	}
	// A watcher whose last subscriber just left may stop between lookup and
	// add; then start a fresh one.
	for !m.watcherFor(id, s, tp).add(c) {
	}
	m.watchClose(c, id)
	return nil
}

// watchClose unsubscribes c from id when the connection closes, registering
// the hook once per pair. An explicit unsubscribe keeps the mark: the hook
// stays registered and is harmless for a pair no longer subscribed.
func (m *Module) watchClose(c *rpc.Conn, id string) {
	k := closeKey{c, id}
	m.mu.Lock()
	if m.closers[k] {
		m.mu.Unlock()
		return
	}
	m.closers[k] = true
	m.mu.Unlock()
	// Runs at once if the connection already closed while we subscribed.
	c.OnClose(func() {
		m.mu.Lock()
		delete(m.closers, k)
		m.mu.Unlock()
		m.unsubscribe(c, id)
	})
}

func (m *Module) watcherFor(id string, s *sessions.Session, tp providers.TranscriptProvider) *watcher {
	m.mu.Lock()
	defer m.mu.Unlock()
	if w := m.watchers[id]; w != nil {
		return w
	}
	w := newWatcher(s, tp, m.log)
	// The UI does not always unsubscribe a closed tab, so the watcher also
	// ends when its session is gone.
	w.alive = func() bool {
		cur, ok := m.sessions.Get(id)
		return ok && cur == s
	}
	w.gone = func() { m.drop(id, w) }
	m.watchers[id] = w
	go w.run()
	return w
}

func (m *Module) drop(id string, w *watcher) {
	m.mu.Lock()
	if m.watchers[id] == w {
		delete(m.watchers, id)
	}
	m.mu.Unlock()
	w.close()
}

func (m *Module) unsubscribe(c *rpc.Conn, id string) {
	m.mu.Lock()
	w := m.watchers[id]
	m.mu.Unlock()
	if w == nil {
		return
	}
	if w.remove(c) == 0 {
		m.drop(id, w)
	}
}
