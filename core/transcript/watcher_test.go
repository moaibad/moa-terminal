package transcript

import (
	"context"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"moa/core/providers"
	"moa/daemon/rpc"
	"moa/proto"
)

// fakeSource is a session whose output time the test sets.
type fakeSource struct{ out atomic.Int64 }

func (f *fakeSource) Info() proto.Session           { return proto.Session{ID: "s1"} }
func (f *fakeSource) Ref() providers.SessionRef     { return providers.SessionRef{AgentSessionID: "a1"} }
func (f *fakeSource) LastOutput() time.Time         { return time.Unix(0, f.out.Load()) }
func (f *fakeSource) Turn() (busy bool, known bool) { return false, false }

// slowTranscript answers its first load at once and blocks every later one
// until release is closed (like a slow `agy acp`).
type slowTranscript struct {
	loads   atomic.Int32
	release chan struct{}
}

func (f *slowTranscript) LoadTranscript(ctx context.Context, _ providers.SessionRef) ([]proto.Message, error) {
	if f.loads.Add(1) > 1 {
		select {
		case <-f.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return []proto.Message{{ID: "m1"}}, nil
}

func TestBusyChangesWhileALoadIsSlow(t *testing.T) {
	src := &fakeSource{}
	tp := &slowTranscript{release: make(chan struct{})}
	w := newWatcher(src, tp, slog.New(slog.NewTextHandler(io.Discard, nil)))
	c := rpc.NewConn()
	w.add(c)
	next(t, c) // the initial reset
	go w.run()
	defer w.close()
	if u := next(t, c); len(u.Upserts) != 1 {
		t.Fatalf("want the first load: %+v", u)
	}
	w.reload.Store(true) // the next load hangs
	deadline := time.Now().Add(5 * time.Second)
	for tp.loads.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	src.out.Store(time.Now().UnixNano()) // the agent prints: busy
	if u := next(t, c); !u.Busy || len(u.Upserts) != 0 {
		t.Fatalf("want busy while the load hangs: %+v", u)
	}
	if u := next(t, c); u.Busy {
		t.Fatalf("want idle again once output stops: %+v", u)
	}
	close(tp.release)
}

func TestCloseHookOncePerConnectionAndSession(t *testing.T) {
	m := New(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	c := rpc.NewConn()
	r := rpc.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)))
	r.Attach(c)
	for range 5 {
		m.watchClose(c, "s1")
	}
	m.watchClose(c, "s2")
	if len(m.closers) != 2 {
		t.Fatalf("want one hook per session, got %d", len(m.closers))
	}
	r.Detach(c)
	if len(m.closers) != 0 {
		t.Fatalf("hooks must forget themselves on close: %d left", len(m.closers))
	}
}

func TestIdleBackoffLeavesABusySessionAlone(t *testing.T) {
	for _, c := range []struct {
		name   string
		every  time.Duration
		silent time.Duration
		want   time.Duration
	}{
		{"just spoke", fallback, 0, fallback},
		{"silent, but not long enough", fallback, idleAfter - time.Second, fallback},
		{"silent long enough settles", fallback, idleAfter + time.Second, idleEvery},
		{"a provider that already waits longer keeps its own", time.Minute, idleAfter * 2, time.Minute},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := idleBackoff(c.every, c.silent); got != c.want {
				t.Fatalf("idleBackoff(%v, %v) = %v, want %v", c.every, c.silent, got, c.want)
			}
		})
	}
}

// idleProbe is a provider whose load starts an agent process of its own, so
// it may only be read while the agent is quiet (agy).
type idleProbe struct {
	loads atomic.Int32
	idle  time.Duration
}

func (f *idleProbe) LoadTranscript(context.Context, providers.SessionRef) ([]proto.Message, error) {
	f.loads.Add(1)
	return []proto.Message{{ID: "m1"}}, nil
}

func (f *idleProbe) ProbeIdleAfter() time.Duration { return f.idle }

func TestLoadWaitsForTheAgentToStopPrinting(t *testing.T) {
	src := &fakeSource{}
	src.out.Store(time.Now().UnixNano())
	tp := &idleProbe{idle: 1500 * time.Millisecond}
	w := newWatcher(src, tp, slog.New(slog.NewTextHandler(io.Discard, nil)))
	go w.run()
	defer w.close()
	// The agent keeps printing: not one load, not even the first.
	until := time.Now().Add(time.Second)
	for time.Now().Before(until) {
		src.out.Store(time.Now().UnixNano())
		time.Sleep(50 * time.Millisecond)
	}
	if n := tp.loads.Load(); n != 0 {
		t.Fatalf("want no load while the agent prints, got %d", n)
	}
	// It goes quiet: the chat catches up.
	deadline := time.Now().Add(5 * time.Second)
	for tp.loads.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if tp.loads.Load() == 0 {
		t.Fatal("want a load once the output settled")
	}
}

func TestHeldForProbe(t *testing.T) {
	const idle = 5 * time.Second
	for _, c := range []struct {
		name    string
		idle    time.Duration
		silent  time.Duration
		working bool
		want    bool
	}{
		{"a provider with no process of its own is never held", 0, 0, true, false},
		{"still printing", idle, time.Second, false, true},
		{"quiet long enough", idle, idle + time.Second, false, false},
		{"a tool call still running keeps the turn alive", idle, idle + time.Second, true, true},
		{"a step left running by a killed agent must not freeze the chat", idle, idleAfter + time.Second, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := heldForProbe(c.idle, c.silent, c.working); got != c.want {
				t.Fatalf("heldForProbe(%v, %v, %v) = %v, want %v", c.idle, c.silent, c.working, got, c.want)
			}
		})
	}
}

func TestToolRunningLooksAtTheLastCall(t *testing.T) {
	tool := func(status string) proto.Block {
		return proto.Block{Kind: "tool", Tool: &proto.ToolBlock{Status: status}}
	}
	text := proto.Block{Kind: "text", Text: "hi"}
	for _, c := range []struct {
		name string
		msgs []proto.Message
		want bool
	}{
		{"empty", nil, false},
		{"no tool call at all", []proto.Message{{Blocks: []proto.Block{text}}}, false},
		{"the last call runs", []proto.Message{{Blocks: []proto.Block{tool("done")}}, {Blocks: []proto.Block{tool("running")}}}, true},
		{"the last call finished", []proto.Message{{Blocks: []proto.Block{tool("running")}}, {Blocks: []proto.Block{tool("done"), text}}}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := toolRunning(c.msgs); got != c.want {
				t.Fatalf("toolRunning = %v, want %v", got, c.want)
			}
		})
	}
}
