// Package usage tracks remaining subscription limits per provider: pushed by
// claude's statusLine, polled for agy.
package usage

import (
	"context"
	"encoding/json"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"moa/core/config"
	"moa/core/providers"
	"moa/core/providers/registry"
	"moa/core/sessions"
	"moa/daemon/rpc"
	"moa/proto"
)

type Module struct {
	cfg      *config.Service
	reg      *registry.Registry
	sessions *sessions.Manager
	log      *slog.Logger
	router   *rpc.Router

	mu      sync.Mutex
	byProv  map[string]proto.ProfileUsage // keyed by provider id
	conns   int
	kick    map[string]chan struct{}
}

func New(cfg *config.Service, reg *registry.Registry, s *sessions.Manager, log *slog.Logger) *Module {
	m := &Module{cfg: cfg, reg: reg, sessions: s, log: log, byProv: map[string]proto.ProfileUsage{}, kick: map[string]chan struct{}{}}
	_ = config.ReadJSON(m.file(), &m.byProv)
	return m
}

func (m *Module) Name() string { return "usage" }
func (m *Module) file() string { return filepath.Join(m.cfg.Paths().State(), "usage.json") }

func (m *Module) Register(r *rpc.Router) {
	m.router = r
	r.Handle("usage.get", func(ctx context.Context, c *rpc.Conn, _ json.RawMessage) (any, error) {
		return m.snapshot(), nil
	})
	r.Handle("usage.refresh", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.UsageRefresh](data)
		if err != nil {
			return nil, err
		}
		if p, ok := m.cfg.Current().Profile(req.ProfileID); ok {
			m.mu.Lock()
			ch := m.kick[p.Provider]
			m.mu.Unlock()
			if ch != nil {
				select {
				case ch <- struct{}{}:
				default:
				}
			}
		}
		return nil, nil
	})
	r.OnConnCount(func(n int) {
		m.mu.Lock()
		first := m.conns == 0 && n > 0
		m.conns = n
		kicks := m.kick
		m.mu.Unlock()
		if first { // a window opened: refresh polled providers once
			for _, ch := range kicks {
				select {
				case ch <- struct{}{}:
				default:
				}
			}
		}
	})
	r.OnIngest("statusline", func(moaID string, payload []byte) {
		s, ok := m.sessions.Get(moaID)
		if !ok {
			return
		}
		ui, ok := s.Provider().(providers.UsageIngester)
		if !ok {
			return
		}
		if ws, ok := ui.UsageFromStatusline(payload); ok {
			m.store(s.Provider().ID(), ws, "")
		}
	})
	for _, id := range m.reg.IDs() {
		p, _ := m.reg.Get(id)
		if poller, ok := p.(providers.UsagePoller); ok {
			ch := make(chan struct{}, 1)
			m.kick[id] = ch
			go m.pollLoop(id, poller, ch)
		}
	}
}

// pollLoop only polls while a window is open: nobody looks at usage
// otherwise, and `agy -p /usage` is not free in time/CPU.
func (m *Module) pollLoop(id string, p providers.UsagePoller, kick chan struct{}) {
	t := time.NewTicker(p.PollInterval())
	defer t.Stop()
	for {
		select {
		case <-t.C:
		case <-kick:
		}
		m.mu.Lock()
		active := m.conns > 0
		m.mu.Unlock()
		if !active || !m.providerInUse(id) {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		ws, err := p.PollUsage(ctx)
		cancel()
		if err != nil {
			m.log.Warn("usage poll", "provider", id, "err", err)
			m.store(id, nil, err.Error())
			continue
		}
		m.store(id, ws, "")
	}
}

func (m *Module) providerInUse(id string) bool {
	for _, p := range m.cfg.Current().Profiles {
		if p.Provider == id {
			return true
		}
	}
	return false
}

func (m *Module) store(provider string, ws []proto.UsageWindow, errMsg string) {
	m.mu.Lock()
	prev := m.byProv[provider]
	u := proto.ProfileUsage{Windows: ws, UpdatedAt: time.Now().UTC().Format(time.RFC3339), Error: errMsg}
	if errMsg != "" && len(ws) == 0 {
		u.Windows = prev.Windows // keep the last good numbers, show the error
	}
	m.byProv[provider] = u
	copyMap := map[string]proto.ProfileUsage{}
	for k, v := range m.byProv {
		copyMap[k] = v
	}
	m.mu.Unlock()
	_ = config.WriteJSON(m.file(), copyMap)
	if m.router != nil {
		m.router.Broadcast("usage.updated", m.snapshot())
	}
}

// snapshot maps provider usage onto every profile using that provider.
func (m *Module) snapshot() []proto.ProfileUsage {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []proto.ProfileUsage{}
	for _, p := range m.cfg.Current().Profiles {
		u, ok := m.byProv[p.Provider]
		if !ok {
			continue
		}
		u.ProfileID = p.ID
		out = append(out, u)
	}
	return out
}
