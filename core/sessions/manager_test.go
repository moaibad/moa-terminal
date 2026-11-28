package sessions

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"moa/core/config"
	"moa/core/home"
	"moa/core/providers"
	"moa/core/providers/registry"
	"moa/core/pty"
	"moa/proto"
)

func TestValidateCreate(t *testing.T) {
	ok := []proto.SessionCreate{
		{Mode: proto.ModeNew},
		{Mode: proto.ModeNew, Model: "opus[1m]", Effort: "high"},
		{Mode: proto.ModeNew, Model: "ninerouter/thirty/x"},
		{Mode: proto.ModeNew, Model: "9router/claude-opus-4.6"},
		{Mode: proto.ModeResume},
		{Mode: proto.ModeResume, ResumeID: "3f1c2b9e-1a2b-4c3d-8e9f-0123456789ab"},
		{Mode: proto.ModeResume, ResumeID: "ses_2a1B3c"},
	}
	for _, req := range ok {
		if err := validateCreate(&req); err != nil {
			t.Errorf("%+v: %v", req, err)
		}
	}
	bad := []proto.SessionCreate{
		{Mode: proto.ModeResume, ResumeID: "--dangerously-skip-permissions"},
		{Mode: proto.ModeResume, ResumeID: "abc&calc"},
		{Mode: proto.ModeResume, ResumeID: "a b"},
		{Mode: proto.ModeNew, Model: "--settings"},
		{Mode: proto.ModeNew, Model: "-x"},
		{Mode: proto.ModeNew, Effort: "/high"},
		{Mode: proto.ModeNew, Model: "a&b"},
	}
	for _, req := range bad {
		if err := validateCreate(&req); err == nil {
			t.Errorf("%+v: expected an error", req)
		}
	}
	req := proto.SessionCreate{Mode: proto.ModeNew, ResumeID: "--flag"}
	if err := validateCreate(&req); err != nil || req.ResumeID != "" {
		t.Fatalf("resume id must be dropped outside resume: %+v %v", req, err)
	}
}

type recorder struct {
	mu     sync.Mutex
	events []string
}

func (r *recorder) emit(typ string, _ any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, typ)
}

func (r *recorder) list() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.events...)
}

func testManager(t *testing.T) (*Manager, *recorder) {
	paths := home.Paths{Root: t.TempDir()}
	if err := paths.Ensure(); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	m := NewManager(config.NewService(paths, nil, nil), registry.New(providers.Deps{Paths: paths, Log: log}), nil, log)
	rec := &recorder{}
	m.emit = rec.emit
	return m, rec
}

// add registers a running cmd.exe as a session, the way Create does.
func addCmdSession(t *testing.T, m *Manager, id string) *Session {
	proc, err := pty.Start(`C:\Windows\System32\cmd.exe`, nil, nil, "", 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{
		info: proto.Session{ID: id, State: proto.StateRunning},
		proc: proc, out: newRing(1 << 12), subs: map[int]chan []byte{}, done: make(chan struct{}),
	}
	m.mu.Lock()
	m.sessions[id] = s
	m.order = append(m.order, id)
	m.mu.Unlock()
	go s.pump()
	go m.wait(s)
	return s
}

func TestRemoveWaitsThenCleansAndSilencesUpdates(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("ConPTY test")
	}
	m, rec := testManager(t)
	s := addCmdSession(t, m, "abc123")
	state := m.cfg.Paths().SessionState("abc123")
	if err := os.MkdirAll(state, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := m.Remove("abc123"); err != nil {
		t.Fatal(err)
	}
	if !waitClosed(s.done, 0) {
		t.Fatal("Remove returned while the agent still ran")
	}
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatalf("state dir left: %v", err)
	}
	m.emitUpdated(s) // a late title/model poll
	ev := rec.list()
	if len(ev) == 0 || ev[len(ev)-1] != "session.removed" {
		t.Fatalf("events: %v", ev)
	}
	if _, ok := m.Get("abc123"); ok {
		t.Fatal("session still listed")
	}
}

func TestCleanStaleState(t *testing.T) {
	m, _ := testManager(t)
	stale := m.cfg.Paths().SessionState("old")
	live := m.cfg.Paths().SessionState("live")
	for _, d := range []string{stale, live} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	m.sessions["live"] = &Session{done: make(chan struct{})}
	m.CleanStaleState()
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale dir left: %v", err)
	}
	if _, err := os.Stat(live); err != nil {
		t.Fatalf("live dir removed: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(stale)); err != nil {
		t.Fatal("sessions folder itself must stay")
	}
}
