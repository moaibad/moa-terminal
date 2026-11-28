// Package history lists past conversations per project for the profile's
// provider, so they can be resumed.
package history

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"moa/core/config"
	"moa/core/providers"
	"moa/core/providers/registry"
	"moa/daemon/rpc"
	"moa/proto"
)

const cacheFor = 10 * time.Second

type Module struct {
	cfg *config.Service
	reg *registry.Registry

	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	at   time.Time
	list []proto.HistoryEntry
}

func New(cfg *config.Service, reg *registry.Registry) *Module {
	return &Module{cfg: cfg, reg: reg, cache: map[string]cached{}}
}

func (m *Module) Name() string { return "history" }

func (m *Module) Register(r *rpc.Router) {
	r.Handle("history.list", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.HistoryList](data)
		if err != nil {
			return nil, err
		}
		return m.List(ctx, req)
	})
}

func (m *Module) List(ctx context.Context, req proto.HistoryList) ([]proto.HistoryEntry, error) {
	c := m.cfg.Current()
	project, ok := c.Project(req.ProjectID)
	if !ok {
		return nil, fmt.Errorf("proyek tidak ditemukan")
	}
	profile, ok := c.Profile(req.ProfileID)
	if !ok {
		return nil, fmt.Errorf("profil tidak ditemukan")
	}
	prov, ok := m.reg.Get(profile.Provider)
	if !ok {
		return nil, fmt.Errorf("provider tidak dikenal")
	}
	hp, ok := prov.(providers.HistoryProvider)
	if !ok {
		return []proto.HistoryEntry{}, nil
	}
	key := profile.Provider + "|" + project.Dir
	m.mu.Lock()
	hit, fresh := m.cache[key]
	m.mu.Unlock()
	list := hit.list
	if !fresh || time.Since(hit.at) > cacheFor {
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		var err error
		if list, err = hp.ListHistory(ctx, project.Dir); err != nil {
			return nil, err
		}
		m.mu.Lock()
		m.cache[key] = cached{at: time.Now(), list: list}
		m.mu.Unlock()
	}
	return filter(list, req.Query, req.Limit), nil
}

func filter(list []proto.HistoryEntry, q string, limit int) []proto.HistoryEntry {
	q = strings.ToLower(strings.TrimSpace(q))
	out := make([]proto.HistoryEntry, 0, len(list))
	for _, e := range list {
		if q != "" && !strings.Contains(strings.ToLower(e.Title), q) {
			continue
		}
		out = append(out, e)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}
