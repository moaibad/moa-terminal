// Package prompts surfaces "the agent needs an answer" moments: structured
// questions/permissions from providers, plus a needs-input flag from hooks
// that makes the UI open its generic (screen + keys) popup.
package prompts

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"reflect"
	"sync"
	"time"

	"moa/core/providers"
	"moa/core/sessions"
	"moa/daemon/rpc"
	"moa/proto"
)

const (
	tick     = 700 * time.Millisecond
	fallback = 5 * time.Second
	// stepPause lets a TUI react between keystroke steps of one answer.
	stepPause = 350 * time.Millisecond
	boxPoll   = time.Second
	boxSettle = 5 * time.Second
)

type Module struct {
	sessions *sessions.Manager
	log      *slog.Logger
	router   *rpc.Router

	mu    sync.Mutex
	state map[string]*sessionPrompts // by session id
}

type sessionPrompts struct {
	prompts    []proto.Prompt
	needsInput bool
	watching   bool
	boxWatch   bool // clearWhenBoxReturns is running
}

func New(s *sessions.Manager, log *slog.Logger) *Module {
	return &Module{sessions: s, log: log, state: map[string]*sessionPrompts{}}
}

func (m *Module) Name() string { return "prompts" }

func (m *Module) Register(r *rpc.Router) {
	m.router = r
	r.Handle("prompts.get", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.SessionRef](data)
		if err != nil {
			return nil, err
		}
		m.ensureWatch(req.ID)
		return m.update(req.ID), nil
	})
	r.Handle("prompts.answer", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.PromptAnswer](data)
		if err != nil {
			return nil, err
		}
		return nil, m.answer(ctx, req)
	})
	r.Handle("prompts.dismiss", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.SessionRef](data)
		if err != nil {
			return nil, err
		}
		m.setNeedsInput(req.ID, false)
		return nil, nil
	})
	r.OnIngest("hook", func(moaID string, payload []byte) {
		s, ok := m.sessions.Get(moaID)
		if !ok {
			return
		}
		if hp, ok := s.Provider().(providers.HookPrompter); ok {
			if ps, ok := hp.PromptsFromHook(moaID, payload); ok {
				m.mu.Lock()
				st := m.get(moaID)
				changed := !reflect.DeepEqual(st.prompts, ps) && !(len(st.prompts) == 0 && len(ps) == 0)
				st.prompts = ps
				m.mu.Unlock()
				if changed {
					m.broadcast(moaID)
				}
			}
		}
		if hc, ok := s.Provider().(providers.HookConsumer); ok {
			if needs, known := hc.NeedsInputFromHook(payload); known {
				m.setNeedsInput(moaID, needs)
				if needs {
					go m.clearWhenBoxReturns(moaID)
				}
			}
		}
		m.ensureWatch(moaID)
	})
}

func (m *Module) get(id string) *sessionPrompts {
	st := m.state[id]
	if st == nil {
		st = &sessionPrompts{}
		m.state[id] = st
	}
	return st
}

func (m *Module) update(id string) proto.PromptsUpdate {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.get(id)
	ps := st.prompts
	if ps == nil {
		ps = []proto.Prompt{}
	}
	return proto.PromptsUpdate{SessionID: id, Prompts: ps, NeedsInput: st.needsInput && len(st.prompts) == 0}
}

// Waiting is whether the session's agent waits on the user: a question or
// permission prompt is open, or its hooks said it needs input.
func (m *Module) Waiting(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.state[id]
	return ok && (len(st.prompts) > 0 || st.needsInput)
}

func (m *Module) broadcast(id string) {
	if m.router != nil {
		m.router.Broadcast("prompts.update", m.update(id))
	}
}

func (m *Module) setNeedsInput(id string, v bool) {
	m.mu.Lock()
	st := m.get(id)
	changed := st.needsInput != v
	st.needsInput = v
	m.mu.Unlock()
	if changed {
		m.broadcast(id)
	}
}

// ensureWatch starts polling structured prompts for sessions whose provider
// supports them. Polls only after output activity (plus a slow fallback).
func (m *Module) ensureWatch(id string) {
	s, ok := m.sessions.Get(id)
	if !ok {
		return
	}
	pp, ok := s.Provider().(providers.PromptProvider)
	if !ok {
		return
	}
	m.mu.Lock()
	st := m.get(id)
	if st.watching {
		m.mu.Unlock()
		return
	}
	st.watching = true
	m.mu.Unlock()
	go m.watch(s, pp)
}

func (m *Module) watch(s *sessions.Session, pp providers.PromptProvider) {
	id := s.Info().ID
	t := time.NewTicker(tick)
	defer t.Stop()
	var seen, lastPoll time.Time
	for {
		select {
		case <-s.Done():
			m.mu.Lock()
			delete(m.state, id)
			m.mu.Unlock()
			m.router.Broadcast("prompts.update", proto.PromptsUpdate{SessionID: id, Prompts: []proto.Prompt{}})
			return
		case <-t.C:
		}
		out := s.LastOutput()
		if !out.After(seen) && time.Since(lastPoll) < fallback {
			continue
		}
		seen, lastPoll = out, time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		ps, err := pp.LoadPrompts(ctx, s.Ref())
		cancel()
		if err != nil {
			continue
		}
		m.mu.Lock()
		st := m.get(id)
		changed := !reflect.DeepEqual(st.prompts, ps) && !(len(st.prompts) == 0 && len(ps) == 0)
		st.prompts = ps
		m.mu.Unlock()
		if changed {
			m.broadcast(id)
		}
	}
}

// StartAll makes sure every session gets watched (called on session create).
func (m *Module) Watch(id string) { m.ensureWatch(id) }

func (m *Module) answer(ctx context.Context, a proto.PromptAnswer) error {
	s, ok := m.sessions.Get(a.SessionID)
	if !ok {
		return fmt.Errorf("session not found")
	}
	pp, ok := s.Provider().(providers.PromptProvider)
	if !ok {
		return fmt.Errorf("provider does not support structured answers")
	}
	// Claim the prompt before typing anything: a second click while the
	// keystrokes are still going out must not answer it again.
	pr, ok := m.claim(a.SessionID, a.PromptID)
	if !ok {
		return fmt.Errorf("the question is no longer open")
	}
	m.broadcast(a.SessionID)
	b, err := pp.AnswerPrompt(ctx, s.Ref(), pr, a)
	if err != nil {
		m.restore(a.SessionID, pr) // nothing was typed: it is still open
		m.broadcast(a.SessionID)
		return err
	}
	// Typed under the input lock (a message's paste in between would garble
	// both), and only while the question still has the screen: a stale one
	// (interrupted, its end hook missed) would turn "N" + the answer into a
	// message sent to the agent.
	err = s.WithInputLock(ctx, func() error {
		if visible, known := s.InputBoxVisible(); known && visible {
			return errQuestionGone
		}
		for i, step := range b {
			if i > 0 {
				time.Sleep(stepPause)
			}
			if err := s.Write(step); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if err != errQuestionGone {
			m.restore(a.SessionID, pr)
		}
		m.broadcast(a.SessionID)
		return err
	}
	m.setNeedsInput(a.SessionID, false)
	return nil
}

var errQuestionGone = fmt.Errorf("the question is no longer on the agent's screen; nothing was typed")

// clearWhenBoxReturns ends a hook's "waiting for you" once the agent's
// input box is back: claude sends no hook when a permission is answered in
// the terminal, so the chat bar stayed blocked for the rest of the turn.
// The box must first go away (the dialog drawn after the hook) or stay up
// for boxSettle (a notification with nothing on screen to answer).
func (m *Module) clearWhenBoxReturns(id string) {
	m.mu.Lock()
	st := m.get(id)
	if st.boxWatch {
		m.mu.Unlock()
		return
	}
	st.boxWatch = true
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		// Not get(): it would bring back the state of a closed tab.
		if st, ok := m.state[id]; ok {
			st.boxWatch = false
		}
		m.mu.Unlock()
	}()
	start := time.Now()
	gone := false
	for {
		time.Sleep(boxPoll)
		s, ok := m.sessions.Get(id)
		if !ok || !s.Running() {
			return
		}
		m.mu.Lock()
		needs := m.get(id).needsInput
		m.mu.Unlock()
		if !needs {
			return
		}
		visible, known := s.InputBoxVisible()
		if !known {
			return
		}
		if !visible {
			gone = true
			continue
		}
		if gone || time.Since(start) > boxSettle {
			m.setNeedsInput(id, false)
			return
		}
	}
}

// claim takes a prompt out of the open list. The list is replaced, never
// changed in place: update() hands the old slice out without the lock.
func (m *Module) claim(sessionID, promptID string) (proto.Prompt, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.get(sessionID)
	var pr proto.Prompt
	found := false
	kept := make([]proto.Prompt, 0, len(st.prompts))
	for _, p := range st.prompts {
		if p.ID == promptID && !found {
			pr, found = p, true
			continue
		}
		kept = append(kept, p)
	}
	if found {
		st.prompts = kept
	}
	return pr, found
}

func (m *Module) restore(sessionID string, pr proto.Prompt) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.get(sessionID)
	for _, p := range st.prompts {
		if p.ID == pr.ID {
			return // a poll already brought it back
		}
	}
	st.prompts = append(append(make([]proto.Prompt, 0, len(st.prompts)+1), st.prompts...), pr)
}
