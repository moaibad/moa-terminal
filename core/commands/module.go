// Package commands lists the slash commands a session's agent offers, for
// the chat bar's "/" menu.
package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"moa/core/providers"
	"moa/core/sessions"
	"moa/daemon/rpc"
	"moa/proto"
)

const (
	cacheFor = time.Minute
	// listTimeout bounds one provider listing: the menu should open even
	// when the agent is slow to answer (a slower agy /help keeps running
	// and fills that provider's own cache for the next call).
	listTimeout = 8 * time.Second
)

type cached struct {
	at   time.Time
	list []proto.CommandOption
}

type Module struct {
	sess *sessions.Manager
	log  *slog.Logger

	mu    sync.Mutex
	cache map[string]cached // by provider + "\x00" + project folder
}

func New(sess *sessions.Manager, log *slog.Logger) *Module {
	return &Module{sess: sess, log: log, cache: map[string]cached{}}
}

func (m *Module) Name() string { return "commands" }

func (m *Module) Register(r *rpc.Router) {
	r.Handle("commands.list", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.CommandsList](data)
		if err != nil {
			return nil, err
		}
		s, ok := m.sess.Get(req.SessionID)
		if !ok {
			return nil, fmt.Errorf("session %q not found", req.SessionID)
		}
		cl, ok := s.Provider().(providers.CommandLister)
		if !ok {
			return []proto.CommandOption{}, nil
		}
		return m.list(ctx, s.Provider().ID(), cl, s.Ref()), nil
	})
}

// list never fails: a provider that can't read everything returns what it
// has (at least its built-ins) along with the error, which is logged and
// not cached, so the next menu tries again.
func (m *Module) list(ctx context.Context, provider string, cl providers.CommandLister, ref providers.SessionRef) []proto.CommandOption {
	key := provider + "\x00" + ref.ProjectDir
	m.mu.Lock()
	if c, ok := m.cache[key]; ok && time.Since(c.at) < cacheFor {
		m.mu.Unlock()
		return c.list
	}
	m.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	list, err := cl.ListCommands(ctx, ref)
	list = Normalize(list)
	if err != nil {
		m.log.Debug("commands.list", "provider", provider, "err", err)
		return list
	}
	m.mu.Lock()
	m.cache[key] = cached{at: time.Now(), list: list}
	m.mu.Unlock()
	return list
}

// Normalize drops nameless and repeated commands (the first one wins, so a
// provider lists what takes precedence first) and sorts by name.
func Normalize(in []proto.CommandOption) []proto.CommandOption {
	seen := map[string]bool{}
	out := make([]proto.CommandOption, 0, len(in))
	for _, c := range in {
		if c.Name == "" || seen[c.Name] {
			continue
		}
		seen[c.Name] = true
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
