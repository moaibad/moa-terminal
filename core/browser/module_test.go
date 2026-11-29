package browser

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"moa/daemon/rpc"
	"moa/proto"
)

// fakeBus records broadcasts and plays the window: each request is handed to
// onRequest, which may reply.
type fakeBus struct {
	conns     int
	mu        sync.Mutex
	sent      []proto.BrowserRequest
	onRequest func(proto.BrowserRequest)
}

func (b *fakeBus) ConnCount() int { return b.conns }

func (b *fakeBus) Broadcast(typ string, data any) {
	if typ != "browser.request" {
		return
	}
	req := data.(proto.BrowserRequest)
	b.mu.Lock()
	b.sent = append(b.sent, req)
	b.mu.Unlock()
	if b.onRequest != nil {
		go b.onRequest(req)
	}
}

func newTestModule(bus *fakeBus) *Module {
	m := New(func(id string) bool { return id == "s1" }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	m.bus = bus
	return m
}

func TestActResolvedByReply(t *testing.T) {
	bus := &fakeBus{conns: 2}
	m := newTestModule(bus)
	bus.onRequest = func(req proto.BrowserRequest) {
		if req.SessionID != "s1" || req.Action != "open" || req.Args[0] != "example.com" || req.ID == "" {
			t.Errorf("unexpected request %+v", req)
		}
		m.reply(proto.BrowserReply{ID: req.ID, BrowserActReply: proto.BrowserActReply{Text: "opened"}})
		// A second reply for the same id must be ignored, not block or panic.
		m.reply(proto.BrowserReply{ID: req.ID, BrowserActReply: proto.BrowserActReply{Text: "again"}})
	}
	rep, err := m.act(context.Background(), nil, proto.BrowserAct{SessionID: "s1", Action: "open", Args: []string{"example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Text != "opened" {
		t.Fatalf("text = %q", rep.Text)
	}
	if n := m.pendingCount(); n != 0 {
		t.Fatalf("%d pending acts left", n)
	}
}

func TestActWindowError(t *testing.T) {
	bus := &fakeBus{conns: 2}
	m := newTestModule(bus)
	bus.onRequest = func(req proto.BrowserRequest) {
		m.reply(proto.BrowserReply{ID: req.ID, Error: "no such control: 7"})
	}
	_, err := m.act(context.Background(), nil, proto.BrowserAct{SessionID: "s1", Action: "click", Args: []string{"7"}})
	if err == nil || err.Error() != "no such control: 7" {
		t.Fatalf("err = %v", err)
	}
}

func TestActTimeoutAndLateReply(t *testing.T) {
	bus := &fakeBus{conns: 2}
	m := newTestModule(bus)
	m.timeout = 30 * time.Millisecond
	_, err := m.act(context.Background(), nil, proto.BrowserAct{SessionID: "s1", Action: "reload"})
	if !errors.Is(err, ErrNoWindow) {
		t.Fatalf("err = %v", err)
	}
	if n := m.pendingCount(); n != 0 {
		t.Fatalf("%d pending acts left after timeout", n)
	}
	m.reply(proto.BrowserReply{ID: bus.sent[0].ID, BrowserActReply: proto.BrowserActReply{Text: "late"}}) // must not panic
}

func TestUnknownReplyIgnored(t *testing.T) {
	bus := &fakeBus{conns: 2}
	m := newTestModule(bus)
	bus.onRequest = func(req proto.BrowserRequest) {
		m.reply(proto.BrowserReply{ID: "not-" + req.ID, BrowserActReply: proto.BrowserActReply{Text: "wrong"}})
		m.reply(proto.BrowserReply{ID: req.ID, BrowserActReply: proto.BrowserActReply{Text: "right"}})
	}
	rep, err := m.act(context.Background(), nil, proto.BrowserAct{SessionID: "s1", Action: "snapshot"})
	if err != nil || rep.Text != "right" {
		t.Fatalf("rep = %+v, err = %v", rep, err)
	}
}

func TestCallerGoneCancels(t *testing.T) {
	bus := &fakeBus{conns: 2}
	m := newTestModule(bus)
	gone := make(chan struct{})
	bus.onRequest = func(proto.BrowserRequest) { close(gone) }
	_, err := m.act(context.Background(), gone, proto.BrowserAct{SessionID: "s1", Action: "back"})
	if err == nil {
		t.Fatal("expected an error")
	}
	if n := m.pendingCount(); n != 0 {
		t.Fatalf("%d pending acts left", n)
	}
}

func TestNoWindowFailsAtOnce(t *testing.T) {
	bus := &fakeBus{conns: 1} // only the caller
	m := newTestModule(bus)
	start := time.Now()
	_, err := m.act(context.Background(), nil, proto.BrowserAct{SessionID: "s1", Action: "reload"})
	if !errors.Is(err, ErrNoWindow) || time.Since(start) > time.Second {
		t.Fatalf("err = %v after %v", err, time.Since(start))
	}
	if len(bus.sent) != 0 {
		t.Fatal("a request was broadcast with no window")
	}
}

func TestActValidation(t *testing.T) {
	bus := &fakeBus{conns: 2}
	m := newTestModule(bus)
	cases := []struct {
		act  proto.BrowserAct
		want string
	}{
		{proto.BrowserAct{Action: "reload"}, "no session"},
		{proto.BrowserAct{SessionID: "nope", Action: "reload"}, "unknown session"},
		{proto.BrowserAct{SessionID: "s1", Action: "dance"}, "unknown browser action"},
		{proto.BrowserAct{SessionID: "s1", Action: "open"}, "takes 1 argument"},
		{proto.BrowserAct{SessionID: "s1", Action: "open", Args: []string{" "}}, "URL is empty"},
		{proto.BrowserAct{SessionID: "s1", Action: "fill", Args: []string{"3"}}, "takes 2 argument"},
		{proto.BrowserAct{SessionID: "s1", Action: "reload", Args: []string{"x"}}, "takes 0 argument"},
	}
	for _, c := range cases {
		_, err := m.act(context.Background(), nil, c.act)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: err = %v, want %q", c.act, err, c.want)
		}
	}
	if len(bus.sent) != 0 {
		t.Fatal("an invalid act was broadcast")
	}
	if err := Validate("fill", []string{"3", ""}); err != nil {
		t.Fatalf("fill with empty text (clearing a field) rejected: %v", err)
	}
}

// Through the real router: the window's connection gets the event and its
// browser.reply resolves the command's browser.act.
func TestThroughRouter(t *testing.T) {
	r := rpc.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)))
	m := New(func(id string) bool { return id == "s1" }, r.Log())
	m.Register(r)
	window, caller := rpc.NewConn(), rpc.NewConn()
	r.Attach(window)
	r.Attach(caller)

	go func() {
		env := <-window.Outbox()
		if env.Type != "browser.request" {
			t.Errorf("window got %q", env.Type)
			return
		}
		var req proto.BrowserRequest
		_ = json.Unmarshal(env.Data, &req)
		data, _ := json.Marshal(proto.BrowserReply{ID: req.ID, BrowserActReply: proto.BrowserActReply{Data: "iVBO", Mime: "image/png"}})
		if rep := r.Dispatch(context.Background(), window, rpc.Envelope{ID: "w1", Type: "browser.reply", Data: data}); rep.Error != "" {
			t.Errorf("reply: %s", rep.Error)
		}
	}()
	data, _ := json.Marshal(proto.BrowserAct{SessionID: "s1", Action: "screenshot"})
	rep := r.Dispatch(context.Background(), caller, rpc.Envelope{ID: "c1", Type: "browser.act", Data: data})
	if rep.Error != "" {
		t.Fatal(rep.Error)
	}
	var out proto.BrowserActReply
	if err := json.Unmarshal(rep.Data, &out); err != nil || out.Data != "iVBO" || out.Mime != "image/png" {
		t.Fatalf("out = %+v, err = %v", out, err)
	}
}
