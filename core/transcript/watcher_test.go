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
