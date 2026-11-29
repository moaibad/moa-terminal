package sessions

import (
	"context"
	"encoding/json"
	"fmt"

	"moa/core/providers"
	"moa/daemon/rpc"
	"moa/proto"
)

func (m *Manager) Name() string { return "sessions" }

func (m *Manager) Register(r *rpc.Router) {
	m.emit = r.Broadcast

	r.Handle("session.list", func(ctx context.Context, c *rpc.Conn, _ json.RawMessage) (any, error) {
		out := []proto.Session{}
		for _, s := range m.List() {
			out = append(out, s.Info())
		}
		return out, nil
	})
	r.Handle("session.create", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.SessionCreate](data)
		if err != nil {
			return nil, err
		}
		return m.Create(ctx, req)
	})
	r.Handle("session.kill", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.SessionRef](data)
		if err != nil {
			return nil, err
		}
		return nil, m.Kill(req.ID)
	})
	r.Handle("session.remove", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.SessionRef](data)
		if err != nil {
			return nil, err
		}
		return nil, m.Remove(req.ID)
	})

	r.Handle("input.text", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.InputText](data)
		if err != nil {
			return nil, err
		}
		s, err := m.running(req.SessionID)
		if err != nil {
			return nil, err
		}
		// The screen is checked inside writeThenSubmit, once the message's
		// turn to type has come and again right before Enter.
		return nil, writeThenSubmit(ctx, s, s.provider.EncodeText(req.Text), m.log)
	})
	r.Handle("session.screen", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.SessionScreen](data)
		if err != nil {
			return nil, err
		}
		s, ok := m.Get(req.ID)
		if !ok {
			return nil, fmt.Errorf("session not found")
		}
		n := req.Lines
		if n <= 0 || n > 200 {
			n = 40
		}
		lines, ok := s.Screen(n)
		if lines == nil {
			lines = []string{}
		}
		return proto.SessionScreenReply{Lines: lines, OK: ok}, nil
	})
	r.Handle("session.switchModel", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.SessionSwitchModel](data)
		if err != nil {
			return nil, err
		}
		return nil, m.SwitchModel(ctx, req.ID, req.Model)
	})
	r.Handle("input.keys", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.InputKeys](data)
		if err != nil {
			return nil, err
		}
		s, err := m.running(req.SessionID)
		if err != nil {
			return nil, err
		}
		b, err := EncodeKeys(req.Keys)
		if err != nil {
			return nil, err
		}
		return nil, s.Write(b)
	})
	r.Handle("input.stop", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.SessionRef](data)
		if err != nil {
			return nil, err
		}
		s, err := m.running(req.ID)
		if err != nil {
			return nil, err
		}
		return nil, s.Write(s.provider.InterruptKeys())
	})

	// Hooks tell us the agent's session id / transcript path (claude
	// SessionStart, including after /clear).
	r.OnIngest("hook", func(moaID string, payload []byte) {
		s, ok := m.Get(moaID)
		if !ok {
			return
		}
		if tr, ok := s.provider.(providers.TurnReporter); ok {
			if busy, known := tr.TurnFromHook(payload); known {
				s.setTurn(busy)
			}
		}
		hc, ok := s.provider.(providers.HookConsumer)
		if !ok {
			return
		}
		if info, ok := hc.SessionFromHook(payload); ok {
			m.SetSessionInfo(moaID, info)
		}
	})

	// The statusline says which model the agent is actually using.
	r.OnIngest("statusline", func(moaID string, payload []byte) {
		s, ok := m.Get(moaID)
		if !ok {
			return
		}
		mr, ok := s.provider.(providers.ModelReporter)
		if !ok {
			return
		}
		name, ok := mr.ModelFromStatusline(payload)
		if !ok {
			return
		}
		s.mu.Lock()
		changed := s.info.ModelName != name
		s.info.ModelName = name
		s.mu.Unlock()
		if changed {
			m.emitUpdated(s)
		}
	})
}

func (m *Manager) running(id string) (*Session, error) {
	s, ok := m.Get(id)
	if !ok {
		return nil, fmt.Errorf("session not found")
	}
	if !s.Running() {
		return nil, errNotRunning
	}
	return s, nil
}
