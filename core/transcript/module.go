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
	m.mu.Lock()
	w := m.watchers[id]
	if w == nil {
		w = &watcher{s: s, tp: tp, log: m.log, subs: map[*rpc.Conn]bool{}, hashes: map[string]uint64{}, stop: make(chan struct{})}
		m.watchers[id] = w
		go w.run()
	}
	m.mu.Unlock()
	w.add(c)
	c.OnClose(func() { m.unsubscribe(c, id) })
	return nil
}

func (m *Module) unsubscribe(c *rpc.Conn, id string) {
	m.mu.Lock()
	w := m.watchers[id]
	m.mu.Unlock()
	if w == nil {
		return
	}
	if w.remove(c) == 0 {
		m.mu.Lock()
		if m.watchers[id] == w {
			delete(m.watchers, id)
		}
		m.mu.Unlock()
		w.close()
	}
}

type watcher struct {
	s   *sessions.Session
	tp  providers.TranscriptProvider
	log *slog.Logger

	mu       sync.Mutex
	subs     map[*rpc.Conn]bool // value: needs a full reset
	order    []string
	hashes   map[string]uint64
	last     []proto.Message
	ready    bool
	busy     bool
	stop     chan struct{}
	stopOnce sync.Once
}

func (w *watcher) add(c *rpc.Conn) {
	w.mu.Lock()
	w.subs[c] = true
	snap := proto.TranscriptUpdate{SessionID: w.s.Info().ID, Reset: true, Upserts: w.last, Ready: w.ready, Busy: w.busy}
	w.subs[c] = false
	w.mu.Unlock()
	if snap.Upserts == nil {
		snap.Upserts = []proto.Message{}
	}
	c.Event("transcript.update", snap)
}

func (w *watcher) remove(c *rpc.Conn) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.subs, c)
	return len(w.subs)
}

func (w *watcher) close() { w.stopOnce.Do(func() { close(w.stop) }) }

func (w *watcher) run() {
	t := time.NewTicker(tick)
	defer t.Stop()
	minGap, every, quiet := minInterval, fallback, time.Duration(0)
	if tt, ok := w.tp.(providers.TranscriptTiming); ok {
		minGap, every, quiet = tt.TranscriptTiming()
	}
	var lastLoad time.Time
	var seenOutput time.Time
	first := true
	for {
		select {
		case <-w.stop:
			return
		case <-t.C:
		}
		out := w.s.LastOutput()
		busy := time.Since(out) < busyWindow
		// Hooks (claude) say exactly when a turn runs. An interrupted turn
		// may never send Stop, so a turn without output for a while is over.
		if b, known := w.s.Turn(); known {
			busy = b && time.Since(out) < turnQuiet
		}
		changed := out.After(seenOutput) && time.Since(out) >= quiet
		due := first || time.Since(lastLoad) > every || (changed && time.Since(lastLoad) > minGap)
		if !due {
			w.setBusy(busy)
			continue
		}
		first = false
		seenOutput = out
		lastLoad = time.Now()
		ref := w.s.Ref()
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
	if w.busy == busy {
		w.mu.Unlock()
		return
	}
	w.busy = busy
	upd := proto.TranscriptUpdate{SessionID: w.s.Info().ID, Upserts: []proto.Message{}, Ready: w.ready, Busy: busy}
	conns := w.connsLocked()
	w.mu.Unlock()
	for _, c := range conns {
		c.Event("transcript.update", upd)
	}
}

func (w *watcher) connsLocked() []*rpc.Conn {
	out := make([]*rpc.Conn, 0, len(w.subs))
	for c := range w.subs {
		out = append(out, c)
	}
	return out
}

// publish diffs against what clients already have and sends only changes.
func (w *watcher) publish(msgs []proto.Message, ready, busy bool) {
	w.mu.Lock()
	reset := len(msgs) < len(w.order)
	for i := 0; !reset && i < len(w.order); i++ {
		if msgs[i].ID != w.order[i] {
			reset = true
		}
	}
	var upserts []proto.Message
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
	conns := w.connsLocked()
	id := w.s.Info().ID
	w.mu.Unlock()
	if !changed {
		return
	}
	if upserts == nil {
		upserts = []proto.Message{}
	}
	upd := proto.TranscriptUpdate{SessionID: id, Reset: reset, Upserts: upserts, Ready: ready, Busy: busy}
	for _, c := range conns {
		c.Event("transcript.update", upd)
	}
}

func hashMessage(m proto.Message) uint64 {
	b, _ := json.Marshal(m)
	h := fnv.New64a()
	_, _ = h.Write(b)
	return h.Sum64()
}
