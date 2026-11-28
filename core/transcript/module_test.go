package transcript

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"moa/core/providers"
	"moa/core/sessions"
	"moa/daemon/rpc"
	"moa/proto"
)

type fakeTranscript struct{ loads atomic.Int32 }

func (f *fakeTranscript) LoadTranscript(context.Context, providers.SessionRef) ([]proto.Message, error) {
	f.loads.Add(1)
	return []proto.Message{{ID: "m1"}}, nil
}

func newTestWatcher(alive func() bool, gone func()) *watcher {
	return &watcher{
		s: &sessions.Session{}, tp: &fakeTranscript{}, log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		alive: alive, gone: gone,
		subs: map[*rpc.Conn]bool{}, hashes: map[string]uint64{}, stop: make(chan struct{}),
	}
}

func next(t *testing.T, c *rpc.Conn) proto.TranscriptUpdate {
	t.Helper()
	select {
	case env := <-c.Outbox():
		var u proto.TranscriptUpdate
		if err := json.Unmarshal(env.Data, &u); err != nil {
			t.Fatal(err)
		}
		return u
	case <-time.After(5 * time.Second):
		t.Fatal("no event")
	}
	return proto.TranscriptUpdate{}
}

func TestWatcherStopsWhenSessionIsGone(t *testing.T) {
	var alive atomic.Bool
	alive.Store(true)
	gone := make(chan struct{})
	var w *watcher
	w = newTestWatcher(alive.Load, func() { w.close(); close(gone) })
	c := rpc.NewConn()
	if !w.add(c) {
		t.Fatal("add on a live watcher")
	}
	if u := next(t, c); !u.Reset {
		t.Fatalf("first event must be a reset: %+v", u)
	}
	done := make(chan struct{})
	go func() { w.run(); close(done) }()
	if u := next(t, c); len(u.Upserts) != 1 {
		t.Fatalf("want the loaded message: %+v", u)
	}
	alive.Store(false) // the tab was closed without unsubscribing
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("watcher kept running for a removed session")
	}
	<-gone
	if w.add(rpc.NewConn()) {
		t.Fatal("a stopped watcher must refuse new subscribers")
	}
}
