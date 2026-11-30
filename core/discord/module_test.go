package discord

import (
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"moa/proto"
)

// app is a fake Discord app: it accepts connections and records every
// SET_ACTIVITY it gets.
type app struct {
	t     *testing.T
	sets  chan map[string]any
	conns []net.Conn
	dials int
	down  bool
}

func newApp(t *testing.T) *app {
	a := &app{t: t, sets: make(chan map[string]any, 16)}
	old := dialer
	dialer = a.dial
	t.Cleanup(func() {
		dialer = old
		for _, c := range a.conns {
			c.Close()
		}
	})
	return a
}

func (a *app) dial() (io.ReadWriteCloser, error) {
	a.dials++
	if a.down {
		return nil, errNotRunning
	}
	ours, theirs := net.Pipe()
	a.conns = append(a.conns, ours)
	go func() {
		if _, _, err := readFrame(ours); err != nil {
			return
		}
		ready, _ := json.Marshal(map[string]any{"evt": "READY", "data": map[string]any{"user": map[string]any{"username": "moa"}}})
		_ = writeFrame(ours, opFrame, ready)
		for {
			op, p, err := readFrame(ours)
			if err != nil || op == opClose {
				return
			}
			var m map[string]any
			_ = json.Unmarshal(p, &m)
			a.sets <- m
		}
	}()
	return theirs, nil
}

// next is the activity of the next SET_ACTIVITY (nil: a clear).
func (a *app) next() map[string]any {
	a.t.Helper()
	select {
	case m := <-a.sets:
		act, _ := m["args"].(map[string]any)["activity"].(map[string]any)
		return act
	case <-time.After(2 * time.Second):
		a.t.Fatal("no SET_ACTIVITY")
		return nil
	}
}

func (a *app) none() {
	a.t.Helper()
	select {
	case m := <-a.sets:
		a.t.Fatalf("unexpected SET_ACTIVITY %v", m)
	case <-time.After(50 * time.Millisecond):
	}
}

func testModule(enabled bool) *Module {
	m := &Module{opt: Options{Log: slog.New(slog.DiscardHandler)}, wake: make(chan struct{}, 1)}
	m.settings = normalize(proto.DiscordSettings{Enabled: enabled})
	m.status = proto.DiscordStatus{State: "off"}
	return m
}

func TestStepOffNeverDials(t *testing.T) {
	a := newApp(t)
	m := testModule(false)
	l := &link{st: newSteady(settle), pid: 7}
	m.step(l, t0, sample())
	if a.dials != 0 || m.snapshot().Status.State != "off" || m.snapshot().Preview == nil {
		t.Fatalf("dials %d, %+v", a.dials, m.snapshot())
	}
	m.opt.Dev = true
	m.settings.Enabled = true
	m.step(l, t0, sample())
	if a.dials != 0 || m.snapshot().Status.State != "dev" {
		t.Fatalf("a dev daemon dialed: %d, %+v", a.dials, m.snapshot().Status)
	}
}

func TestStepRetriesWhileDiscordIsClosed(t *testing.T) {
	a := newApp(t)
	a.down = true
	m := testModule(true)
	l := &link{st: newSteady(settle), pid: 7}
	m.step(l, t0, sample())
	m.step(l, t0.Add(10*time.Second), sample())
	if a.dials != 1 || m.snapshot().Status.State != "noDiscord" {
		t.Fatalf("dials %d, status %+v", a.dials, m.snapshot().Status)
	}
	a.down = false
	m.step(l, t0.Add(retryAfter), sample())
	if a.dials != 2 || m.snapshot().Status != (proto.DiscordStatus{State: "connected", User: "moa"}) {
		t.Fatalf("dials %d, status %+v", a.dials, m.snapshot().Status)
	}
	if act := a.next(); act["details"] != "Working on work-api" {
		t.Fatalf("activity = %v", act)
	}
}

func TestStepRateLimitsAndClears(t *testing.T) {
	a := newApp(t)
	m := testModule(true)
	l := &link{st: newSteady(settle), pid: 7}
	tabs := sample()
	m.step(l, t0, tabs)
	a.next()

	m.step(l, t0.Add(2*time.Second), tabs) // nothing changed
	a.none()
	m.mu.Lock()
	m.focus = "a"
	m.mu.Unlock()
	m.step(l, t0.Add(4*time.Second), tabs) // changed, but too soon
	a.none()
	m.step(l, t0.Add(minInterval), tabs)
	if act := a.next(); act["details"] != "Working on moa-terminal" {
		t.Fatalf("activity = %v", act)
	}

	m.step(l, t0.Add(2*minInterval), nil) // the last session ended
	if act := a.next(); act != nil {
		t.Fatalf("activity = %v, want a clear", act)
	}

	m.settings.Enabled = false
	m.step(l, t0.Add(3*minInterval), tabs)
	if act := a.next(); act != nil {
		t.Fatalf("turning it off sent %v, want a clear", act)
	}
	if l.c != nil || m.snapshot().Status.State != "off" {
		t.Fatalf("still connected: %+v", m.snapshot().Status)
	}
}

func TestStepReconnectsAfterDiscordQuits(t *testing.T) {
	a := newApp(t)
	m := testModule(true)
	l := &link{st: newSteady(settle), pid: 7}
	m.step(l, t0, sample())
	a.next()
	a.conns[0].Close()
	select {
	case <-l.c.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("the client did not see Discord quit")
	}
	m.step(l, t0.Add(time.Second), sample())
	if m.snapshot().Status.State != "noDiscord" {
		t.Fatalf("status %+v", m.snapshot().Status)
	}
	m.step(l, t0.Add(time.Second+tick), sample())
	if a.dials != 2 {
		t.Fatalf("dials = %d", a.dials)
	}
	a.next() // the presence is sent again on the new connection
}
