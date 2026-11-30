package discord

import "time"

// steady holds each session's shown state until a new one has lasted
// settle: an agent flips between working and idle within seconds, and
// Discord only takes an update every 15 s, so the presence would otherwise
// lag behind a flicker and show a state already gone.
type steady struct {
	settle time.Duration
	byID   map[string]*steadyState
}

type steadyState struct {
	shown, pending AgentState
	since          time.Time
}

func newSteady(settle time.Duration) *steady {
	return &steady{settle: settle, byID: map[string]*steadyState{}}
}

func (s *steady) update(id string, raw AgentState, now time.Time) AgentState {
	e := s.byID[id]
	if e == nil {
		s.byID[id] = &steadyState{shown: raw, pending: raw, since: now}
		return raw
	}
	if raw == e.shown {
		e.pending = raw
		return raw
	}
	if raw != e.pending {
		e.pending, e.since = raw, now
	}
	if now.Sub(e.since) >= s.settle {
		e.shown = raw
	}
	return e.shown
}

// keep forgets sessions that are gone.
func (s *steady) keep(ids map[string]bool) {
	for id := range s.byID {
		if !ids[id] {
			delete(s.byID, id)
		}
	}
}
