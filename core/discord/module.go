// Package discord shows what moa is doing on the user's Discord profile
// (Rich Presence), through the local RPC socket of the Discord desktop app.
// Off until the user turns it on; it never reaches Discord's servers itself.
package discord

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"

	"moa/core/config"
	"moa/core/sessions"
	"moa/daemon/rpc"
	"moa/proto"
)

// ClientID is moa's application in the Discord Developer Portal: it names
// the activity ("Playing moa") and holds the images. It is not a secret.
const ClientID = "1576820240459898982"

const (
	tick        = 2 * time.Second
	minInterval = 15 * time.Second // Discord allows 5 updates per 20 s
	retryAfter  = 30 * time.Second // Discord not running, or it refused
	settle      = 5 * time.Second
)

var errNotRunning = errors.New("discord is not running")

// Options wire the module to the daemon.
type Options struct {
	Config   *config.Service
	Sessions *sessions.Manager
	// State says what a running session's agent is doing; nil, or
	// StateUnknown, leaves the state out.
	State func(*sessions.Session) AgentState
	// Dev daemons never connect: two daemons would fight over one presence.
	Dev bool
	Log *slog.Logger
}

type Module struct {
	opt    Options
	router *rpc.Router
	wake   chan struct{}

	mu       sync.Mutex
	settings proto.DiscordSettings
	status   proto.DiscordStatus
	preview  *proto.DiscordPreview
	focus    string
	// windowSince is when a window connected, zero while none is: an idle
	// presence shows only while moa is open, timed from then.
	windowSince time.Time
}

func New(o Options) *Module {
	m := &Module{opt: o, wake: make(chan struct{}, 1)}
	var s proto.DiscordSettings
	if err := config.ReadJSON(m.file(), &s); err != nil && !errors.Is(err, fs.ErrNotExist) {
		o.Log.Warn("discord.json is unreadable, presence stays off", "err", err)
		s = proto.DiscordSettings{}
	}
	m.settings = normalize(s)
	m.status = proto.DiscordStatus{State: m.idleState()}
	return m
}

func (m *Module) Name() string { return "discord" }
func (m *Module) file() string { return filepath.Join(m.opt.Config.Paths().State(), "discord.json") }

func (m *Module) idleState() string {
	if m.opt.Dev {
		return "dev"
	}
	return "off"
}

func (m *Module) Register(r *rpc.Router) {
	m.router = r
	r.Handle("discord.get", func(ctx context.Context, c *rpc.Conn, _ json.RawMessage) (any, error) {
		return m.snapshot(), nil
	})
	r.Handle("discord.set", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.DiscordSettings](data)
		if err != nil {
			return nil, err
		}
		s, err := validate(req)
		if err != nil {
			return nil, err
		}
		if err := config.WriteJSON(m.file(), s); err != nil {
			return nil, err
		}
		m.mu.Lock()
		m.settings = s
		m.mu.Unlock()
		m.poke()
		m.broadcast()
		return m.snapshot(), nil
	})
	r.Handle("discord.focus", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.DiscordFocus](data)
		if err != nil {
			return nil, err
		}
		m.setFocus(req.SessionID)
		return nil, nil
	})
	// With the window closed, the tab it showed means nothing: the presence
	// falls back to the session that printed last.
	r.OnConnCount(func(n int) {
		m.mu.Lock()
		switch {
		case n == 0:
			m.windowSince = time.Time{}
		case m.windowSince.IsZero():
			m.windowSince = time.Now()
		}
		m.mu.Unlock()
		if n == 0 {
			m.setFocus("")
		}
		m.poke()
	})
	go m.run()
}

func (m *Module) setFocus(id string) {
	m.mu.Lock()
	changed := m.focus != id
	m.focus = id
	m.mu.Unlock()
	if changed {
		m.poke()
	}
}

func (m *Module) poke() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

func (m *Module) snapshot() proto.DiscordSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return proto.DiscordSnapshot{Settings: m.settings, Status: m.status, Preview: m.preview}
}

func (m *Module) broadcast() {
	if m.router != nil {
		m.router.Broadcast("discord.updated", m.snapshot())
	}
}

// setStatus and setPreview tell the window only about real changes.
func (m *Module) setStatus(s proto.DiscordStatus) {
	m.mu.Lock()
	changed := m.status != s
	m.status = s
	m.mu.Unlock()
	if changed {
		m.broadcast()
	}
}

func (m *Module) setPreview(p *proto.DiscordPreview) {
	m.mu.Lock()
	changed := !reflect.DeepEqual(m.preview, p)
	m.preview = p
	m.mu.Unlock()
	if changed {
		m.broadcast()
	}
}

// tabs are the running sessions, each with its settled state.
func (m *Module) tabs(st *steady, now time.Time) []Tab {
	cfg := m.opt.Config.Current()
	alive := map[string]bool{}
	var out []Tab
	for _, s := range m.opt.Sessions.List() {
		if !s.Running() {
			continue
		}
		info := s.Info()
		raw := StateUnknown
		if m.opt.State != nil {
			raw = m.opt.State(s)
		}
		alive[info.ID] = true
		t := Tab{
			ID: info.ID, ProjectID: info.ProjectID, Name: info.Name, Provider: info.Provider,
			Model: info.ModelName, LastOutput: s.LastOutput(), State: st.update(info.ID, raw, now),
		}
		if t.Model == "" {
			t.Model = info.Model
		}
		if p, ok := cfg.Project(info.ProjectID); ok {
			t.Project = p.Name
		}
		t.Started, _ = time.Parse(time.RFC3339, info.CreatedAt)
		out = append(out, t)
	}
	st.keep(alive)
	return out
}

// link is run's state between steps.
type link struct {
	c        *client
	st       *steady
	pid      int
	lastSent *proto.DiscordPreview
	sentAt   time.Time
	sent     bool
	nextDial time.Time
}

func (l *link) drop() {
	if l.c != nil {
		l.c.Close()
		l.c = nil
	}
	l.sent = false
}

// run keeps the presence in step with the sessions for the daemon's life.
func (m *Module) run() {
	t := time.NewTicker(tick)
	defer t.Stop()
	l := &link{st: newSteady(settle), pid: os.Getpid()}
	for {
		var gone <-chan struct{}
		if l.c != nil {
			gone = l.c.Done()
		}
		select {
		case <-t.C:
		case <-m.wake:
		case <-gone:
		}
		now := time.Now()
		m.step(l, now, m.tabs(l.st, now))
	}
}

// step connects while the feature is on, sends a change at most every
// minInterval, and retries quietly while Discord is closed.
func (m *Module) step(l *link, now time.Time, tabs []Tab) {
	m.mu.Lock()
	s, focus, since := m.settings, m.focus, m.windowSince
	m.mu.Unlock()
	preview := Build(tabs, focus, s)
	if preview == nil {
		preview = BuildIdle(since, s)
	}
	m.setPreview(preview)

	if !s.Enabled || m.opt.Dev {
		if l.c != nil {
			_ = l.c.SetActivity(l.pid, nil)
			l.drop()
		}
		l.nextDial = time.Time{}
		m.setStatus(proto.DiscordStatus{State: m.idleState()})
		return
	}
	if l.c != nil {
		select {
		case <-l.c.Done():
			l.drop()
			m.setStatus(proto.DiscordStatus{State: "noDiscord"})
			l.nextDial = now.Add(tick)
		default:
		}
	}
	if l.c == nil {
		if now.Before(l.nextDial) {
			return
		}
		if l.nextDial.IsZero() {
			m.setStatus(proto.DiscordStatus{State: "connecting"})
		}
		l.nextDial = now.Add(retryAfter)
		conn, err := dialer()
		if err != nil {
			m.setStatus(proto.DiscordStatus{State: "noDiscord"})
			return
		}
		c, err := connect(conn, ClientID)
		if err != nil {
			m.opt.Log.Debug("discord handshake failed", "err", err)
			m.setStatus(proto.DiscordStatus{State: "error", Error: err.Error()})
			return
		}
		l.c = c
		m.opt.Log.Info("discord presence connected", "user", c.User)
	}
	m.setStatus(proto.DiscordStatus{State: "connected", User: l.c.User, Error: l.c.Err()})
	if l.sent && reflect.DeepEqual(preview, l.lastSent) {
		return
	}
	if l.sent && now.Sub(l.sentAt) < minInterval {
		return
	}
	if err := l.c.SetActivity(l.pid, toActivity(preview)); err != nil {
		l.drop()
		return
	}
	l.lastSent, l.sentAt, l.sent = preview, now, true
}

// dialer is swapped in tests.
var dialer = dial
