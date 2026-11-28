// Package transcript feeds the chat view: it reloads a session's
// conversation from its provider when the agent produces output and pushes
// only changed messages to subscribed windows.
package transcript

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log/slog"
	"sync"
	"sync/atomic"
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
)

type Module struct {
	sessions *sessions.Manager
	log      *slog.Logger

	mu       sync.Mutex
	watchers map[string]*watcher // by session id
}

func New(s *sessions.Manager, log *slog.Logger) *Module {
	return &Module{sessions: s, log: log, watchers: map[string]*watcher{}}
}

func (m *Module) Name() string { return "transcript" }

type subKey struct{}

func (m *Module) Register(r *rpc.Router) {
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
	// Runs at once if the connection already closed while we subscribed.
	c.OnClose(func() { m.unsubscribe(c, id) })
	return nil
}

func (m *Module) watcherFor(id string, s *sessions.Session, tp providers.TranscriptProvider) *watcher {
	m.mu.Lock()
	defer m.mu.Unlock()
	if w := m.watchers[id]; w != nil {
		return w
	}
	w := &watcher{s: s, tp: tp, log: m.log, subs: map[*rpc.Conn]bool{}, hashes: map[string]uint64{}, stop: make(chan struct{})}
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

type watcher struct {
	s     *sessions.Session
	tp    providers.TranscriptProvider
	log   *slog.Logger
	alive func() bool // false once the session was removed
	gone  func()      // forgets this watcher

	mu      sync.Mutex
	subs    map[*rpc.Conn]bool // value: needs a full reset
	order   []string
	hashes  map[string]uint64
	last    []proto.Message
	ready   bool
	busy    bool
	stopped bool
	// reload asks the loop to load again at its next tick: a (re)subscribe
	// means a client wants current data, not only the last snapshot.
	reload   atomic.Bool
	stop     chan struct{}
	stopOnce sync.Once
}

// add sends the full reset under the lock (Event never blocks), so a
// publish can't slip in between and then be overwritten by an older reset.
// It reports false when the watcher already stopped.
func (w *watcher) add(c *rpc.Conn) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stopped {
		return false
	}
	w.subs[c] = false
	w.reload.Store(true)
	snap := proto.TranscriptUpdate{SessionID: w.s.Info().ID, Reset: true, Upserts: w.last, Ready: w.ready, Busy: w.busy}
	if snap.Upserts == nil {
		snap.Upserts = []proto.Message{}
	}
	c.Event("transcript.update", snap)
	return true
}

func (w *watcher) remove(c *rpc.Conn) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.subs, c)
	return len(w.subs)
}

func (w *watcher) close() {
	w.mu.Lock()
	w.stopped = true
	w.mu.Unlock()
	w.stopOnce.Do(func() { close(w.stop) })
}

func (w *watcher) run() {
	t := time.NewTicker(tick)
	defer t.Stop()
	minGap, every, quiet := minInterval, fallback, time.Duration(0)
	if tt, ok := w.tp.(providers.TranscriptTiming); ok {
		minGap, every, quiet = tt.TranscriptTiming()
	}
	var lastLoad time.Time
	var seenOutput time.Time
	var seenAgent string // conversation id at the last load
	first := true
	for {
		select {
		case <-w.stop:
			return
		case <-t.C:
		}
		if w.alive != nil && !w.alive() {
			w.gone()
			return
		}
		out := w.s.LastOutput()
		busy := time.Since(out) < busyWindow
		// Hooks (claude) say exactly when a turn runs. An interrupted turn
		// may never send Stop, so a turn without output for a while is over.
		if b, known := w.s.Turn(); known {
			busy = b && time.Since(out) < turnQuiet
		}
		changed := out.After(seenOutput) && time.Since(out) >= quiet
		// An agent that waits for quiet output (agy) never goes quiet while
		// it works, so its chat would only catch up when the turn is over:
		// reload now and then anyway while new output keeps coming.
		streaming := quiet > 0 && out.After(seenOutput) && time.Since(lastLoad) > busyRefresh
		// A new tab learns its conversation id after the agent answered (agy:
		// from a listing). If the reload on quiet output came before that, it
		// found no conversation, and an idle agent gives no later trigger:
		// the chat stayed empty until the fallback. Load as soon as it's known.
		found := w.s.Ref().AgentSessionID != seenAgent
		due := first || found || w.reload.Swap(false) || time.Since(lastLoad) > every || (changed && time.Since(lastLoad) > minGap) || streaming
		if !due {
			w.setBusy(busy)
			continue
		}
		first = false
		seenOutput = out
		lastLoad = time.Now()
		ref := w.s.Ref()
		seenAgent = ref.AgentSessionID
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		msgs, err := w.tp.LoadTranscript(ctx, ref)
		cancel()
		if err != nil {
			w.log.Debug("transcript load", "session", ref.MoaID, "err", err)
			w.setBusy(busy)
			continue
		}
		// A new session is ready from the start: its conversation is simply
		// empty until the first message (agy and opencode only get an id then).
		w.publish(msgs, ref.AgentSessionID != "" || len(msgs) > 0 || ref.Mode == proto.ModeNew, busy)
	}
}

func (w *watcher) setBusy(busy bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.busy == busy {
		return
	}
	w.busy = busy
	w.sendLocked(proto.TranscriptUpdate{SessionID: w.s.Info().ID, Upserts: []proto.Message{}, Ready: w.ready, Busy: busy})
}

// sendLocked runs under w.mu so every subscriber sees updates in the order
// the state changed; Send only queues, it never blocks.
func (w *watcher) sendLocked(upd proto.TranscriptUpdate) {
	b, err := json.Marshal(upd)
	if err != nil {
		return
	}
	env := rpc.Envelope{Type: "transcript.update", Data: b}
	for c := range w.subs {
		c.Send(env)
	}
}

// publish diffs against what clients already have and sends only changes.
func (w *watcher) publish(msgs []proto.Message, ready, busy bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	reset := len(msgs) < len(w.order)
	for i := 0; !reset && i < len(w.order); i++ {
		if msgs[i].ID != w.order[i] {
			reset = true
		}
	}
	upserts := []proto.Message{}
	hashes := make(map[string]uint64, len(msgs))
	order := make([]string, len(msgs))
	for i, m := range msgs {
		h := hashMessage(m)
		hashes[m.ID] = h
		order[i] = m.ID
		if reset || w.hashes[m.ID] != h {
			upserts = append(upserts, m)
		}
	}
	changed := reset || len(upserts) > 0 || ready != w.ready || busy != w.busy
	w.order, w.hashes, w.last, w.ready, w.busy = order, hashes, msgs, ready, busy
	if changed {
		w.sendLocked(proto.TranscriptUpdate{SessionID: w.s.Info().ID, Reset: reset, Upserts: upserts, Ready: ready, Busy: busy})
	}
}

func hashMessage(m proto.Message) uint64 {
	b, _ := json.Marshal(m)
	h := fnv.New64a()
	_, _ = h.Write(b)
	return h.Sum64()
}
