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
	// closeUsers stops and removes every session on a conversation, so it
	// can be deleted without the agent writing it back.
	closeUsers func(conversationID string) error
	// openOn finds a running session on a conversation (nil when none).
	openOn func(conversationID string) *providers.OpenSession
	// probeBusy reports that an agent of this provider is working in the
	// folder, so an automatic listing must come from the cache.
	probeBusy func(provider, dir string) bool

	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	at   time.Time
	list []proto.HistoryEntry
}

// New wires the history domain. closeUsers closes the tabs on a conversation
// before it is deleted; openOn finds the tab a rename should go through.
func New(cfg *config.Service, reg *registry.Registry, closeUsers func(string) error, openOn func(string) *providers.OpenSession, probeBusy func(provider, dir string) bool) *Module {
	return &Module{cfg: cfg, reg: reg, closeUsers: closeUsers, openOn: openOn, probeBusy: probeBusy, cache: map[string]cached{}}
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
	r.Handle("history.delete", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.HistoryDelete](data)
		if err != nil {
			return nil, err
		}
		return nil, m.Delete(ctx, req)
	})
	r.Handle("history.rename", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.HistoryRename](data)
		if err != nil {
			return nil, err
		}
		return nil, m.Rename(ctx, req)
	})
}

// Rename gives a conversation a new title, open or not. For claude it is one
// appended line, the same record /rename writes.
func (m *Module) Rename(ctx context.Context, req proto.HistoryRename) error {
	c := m.cfg.Current()
	project, ok := c.Project(req.ProjectID)
	if !ok {
		return fmt.Errorf("project not found")
	}
	profile, ok := c.Profile(req.ProfileID)
	if !ok {
		return fmt.Errorf("profile not found")
	}
	prov, ok := m.reg.Get(profile.Provider)
	if !ok {
		return fmt.Errorf("unknown provider")
	}
	hr, ok := prov.(providers.HistoryRenamer)
	if !ok {
		return fmt.Errorf("%s can't rename conversations", profile.Name)
	}
	var open *providers.OpenSession
	if m.openOn != nil {
		open = m.openOn(req.ID)
	}
	if err := hr.RenameHistory(ctx, project.Dir, req.ID, req.Title, open); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.cache, profile.Provider+"|"+project.Dir)
	m.mu.Unlock()
	return nil
}

// Delete permanently removes a past conversation.
func (m *Module) Delete(ctx context.Context, req proto.HistoryDelete) error {
	c := m.cfg.Current()
	project, ok := c.Project(req.ProjectID)
	if !ok {
		return fmt.Errorf("project not found")
	}
	profile, ok := c.Profile(req.ProfileID)
	if !ok {
		return fmt.Errorf("profile not found")
	}
	prov, ok := m.reg.Get(profile.Provider)
	if !ok {
		return fmt.Errorf("unknown provider")
	}
	hd, ok := prov.(providers.HistoryDeleter)
	if !ok {
		return fmt.Errorf("%s can't delete conversations", profile.Name)
	}
	// An open tab would keep writing the conversation: close it first.
	if m.closeUsers != nil {
		// An agent that didn't stop would write the conversation back.
		if err := m.closeUsers(req.ID); err != nil {
			return fmt.Errorf("couldn't close the open tab first: %w", err)
		}
	}
	if err := hd.DeleteHistory(ctx, project.Dir, req.ID); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.cache, profile.Provider+"|"+project.Dir)
	m.mu.Unlock()
	return nil
}

func (m *Module) List(ctx context.Context, req proto.HistoryList) ([]proto.HistoryEntry, error) {
	c := m.cfg.Current()
	project, ok := c.Project(req.ProjectID)
	if !ok {
		return nil, fmt.Errorf("project not found")
	}
	profile, ok := c.Profile(req.ProfileID)
	if !ok {
		return nil, fmt.Errorf("profile not found")
	}
	prov, ok := m.reg.Get(profile.Provider)
	if !ok {
		return nil, fmt.Errorf("unknown provider")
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
	// An automatic listing is not worth a turn: while the agent works, the
	// recent list keeps what it had (nothing, the first time) and catches up
	// on the next refresh after the turn.
	if req.Auto && m.probeBusy != nil && m.probeBusy(profile.Provider, project.Dir) {
		return filter(list, req.Query, req.Limit), nil
	}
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
