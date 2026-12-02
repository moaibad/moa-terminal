package transcript

import (
	"context"
	"encoding/json"
	"hash/fnv"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"moa/core/providers"
	"moa/daemon/rpc"
	"moa/proto"
)

// source is what a watcher reads from its session (a *sessions.Session);
// an interface so tests can drive output and turns.
type source interface {
	Info() proto.Session
	Ref() providers.SessionRef
	LastOutput() time.Time
	Turn() (busy, known bool)
}

type watcher struct {
	s     source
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

func newWatcher(s source, tp providers.TranscriptProvider, log *slog.Logger) *watcher {
	return &watcher{s: s, tp: tp, log: log, subs: map[*rpc.Conn]bool{}, hashes: map[string]uint64{}, stop: make(chan struct{})}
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

type loaded struct {
	msgs  []proto.Message
	ready bool
	err   error
}

// run ticks on its own while a load is in flight: an agy load starts a
// fresh `agy acp` and may take up to 20 s, and the busy flag (Stop button,
// activity line) must not freeze for that long. At most one load runs at a
// time and only this loop publishes, so updates keep their order.
func (w *watcher) run() {
	t := time.NewTicker(tick)
	defer t.Stop()
	minGap, every, quiet := minInterval, fallback, time.Duration(0)
	if tt, ok := w.tp.(providers.TranscriptTiming); ok {
		minGap, every, quiet = tt.TranscriptTiming()
	}
	probeIdle := providers.ProbeHold(w.tp)
	// Buffered: a load finishing after the loop returned must not block.
	results := make(chan loaded, 1)
	cancelLoad := func() {}
	defer func() { cancelLoad() }()
	inFlight := false
	var lastLoad time.Time
	var seenOutput time.Time
	var seenAgent string // conversation id at the last load
	working := false     // the last load ended on a tool call still running
	first := true
	for {
		select {
		case <-w.stop:
			return
		case r := <-results:
			inFlight = false
			cancelLoad()
			if r.err != nil {
				w.log.Debug("transcript load", "session", w.s.Info().ID, "err", r.err)
				continue
			}
			working = toolRunning(r.msgs)
			w.publish(r.msgs, r.ready)
			continue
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
		w.setBusy(busy)
		if inFlight {
			continue
		}
		// A load that lands inside a running turn kills it, for a provider
		// whose load starts an agent process of its own. Holding costs
		// nothing but lag: the output mark and the reload request stay, so
		// the chat catches up as soon as the turn settles.
		if heldForProbe(probeIdle, time.Since(out), working) {
			continue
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
		asked := w.reload.Swap(false)
		due := first || found || asked || time.Since(lastLoad) > idleBackoff(every, time.Since(out)) || (changed && time.Since(lastLoad) > minGap) || streaming
		if !due {
			continue
		}
		first = false
		seenOutput = out
		lastLoad = time.Now()
		ref := w.s.Ref()
		seenAgent = ref.AgentSessionID
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		cancelLoad = cancel
		inFlight = true
		go func() {
			msgs, err := w.tp.LoadTranscript(ctx, ref)
			// A new session is ready from the start: its conversation is simply
			// empty until the first message (agy and opencode only get an id then).
			results <- loaded{msgs: msgs, ready: ref.AgentSessionID != "" || len(msgs) > 0 || ref.Mode == proto.ModeNew, err: err}
		}()
	}
}

// idleBackoff stretches the reload a session gets anyway, once it has been
// silent for idleAfter. A session left alone needs no reload of its own:
// anything that changes its conversation shows as output first, and that
// still brings the chat back within minInterval. A provider that already
// asks for a longer wait than idleEvery (agy) keeps its own.
func idleBackoff(every, silent time.Duration) time.Duration {
	if silent > idleAfter && idleEvery > every {
		return idleEvery
	}
	return every
}

// heldForProbe keeps an idle-only provider's load out of a running turn.
// A tool call still running at the last load means the turn is alive even
// while it prints nothing, so that load waits for output of its own; after
// idleAfter of silence the agent is idle whatever the transcript says, or a
// step left running by a killed agent would freeze the chat for good.
func heldForProbe(idle, silent time.Duration, working bool) bool {
	if idle <= 0 {
		return false
	}
	if silent < idle {
		return true
	}
	return working && silent < idleAfter
}

// toolRunning reports that the transcript's last tool call had not finished.
func toolRunning(msgs []proto.Message) bool {
	for i := len(msgs) - 1; i >= 0; i-- {
		for j := len(msgs[i].Blocks) - 1; j >= 0; j-- {
			if b := msgs[i].Blocks[j]; b.Kind == "tool" && b.Tool != nil {
				return b.Tool.Status == "running"
			}
		}
	}
	return false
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
// Busy is left to setBusy: a load that began before a busy change must not
// bring the old value back when it finishes.
func (w *watcher) publish(msgs []proto.Message, ready bool) {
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
	changed := reset || len(upserts) > 0 || ready != w.ready
	w.order, w.hashes, w.last, w.ready = order, hashes, msgs, ready
	if changed {
		w.sendLocked(proto.TranscriptUpdate{SessionID: w.s.Info().ID, Reset: reset, Upserts: upserts, Ready: ready, Busy: w.busy})
	}
}

func hashMessage(m proto.Message) uint64 {
	b, _ := json.Marshal(m)
	h := fnv.New64a()
	_, _ = h.Write(b)
	return h.Sum64()
}
