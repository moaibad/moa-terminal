// Package sessions owns every running agent: its PTY, output buffer and
// metadata. Everything else (chat view, prompts, input) goes through here.
package sessions

import (
	"sync"
	"sync/atomic"
	"time"

	"moa/core/providers"
	"moa/core/pty"
	"moa/proto"
)

const subscriberQueue = 256

// Session is one running (or exited) agent.
type Session struct {
	provider providers.Provider

	mu         sync.Mutex
	info       proto.Session
	ref        providers.SessionRef
	proc       *pty.Process
	out        *ring
	subs       map[int]chan []byte
	nextSub    int
	cols, rows int
	scr        *screen // the terminal as drawn (nil in tests that build a Session by hand)
	redraw     bool    // next resize after an attach should force a repaint
	removed    bool    // guarded by Manager.emitMu, not mu

	lastOutput atomic.Int64 // unix nanos
	inputMu    sync.Mutex   // one message typed at a time (writeThenSubmit)
	turn       atomic.Int32 // from hooks: 0 unknown, 1 idle, 2 working
	turnAt     atomic.Int64 // unix nanos of the last setTurn
	done       chan struct{}
}

func (s *Session) Info() proto.Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.info
}

func (s *Session) Ref() providers.SessionRef {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.ref
	r.AgentSessionID = s.info.AgentSessionID
	return r
}

func (s *Session) Provider() providers.Provider { return s.provider }

// LastOutput is when the agent last printed something (activity signal for
// transcript/prompt refreshes).
func (s *Session) LastOutput() time.Time { return time.Unix(0, s.lastOutput.Load()) }

// Turn is whether the agent is working on a turn, when its hooks say so.
func (s *Session) Turn() (busy, known bool) {
	switch s.turn.Load() {
	case 1:
		return false, true
	case 2:
		if s.turnEndedOnScreen() {
			s.setTurn(false)
			return false, true
		}
		return true, true
	}
	return false, false
}

// turnSettle gives the TUI time to draw its busy state after the hook that
// started the turn.
const turnSettle = 3 * time.Second

// turnEndedOnScreen: a turn stopped with Esc sends no Stop hook, so the
// tab stayed "working" (Stop button, Esc on an empty chat bar sent to an
// idle agent) until its output went quiet. The provider can tell from its
// screen that the turn is over.
func (s *Session) turnEndedOnScreen() bool {
	r, ok := s.provider.(providers.ScreenTurnReader)
	if !ok || time.Since(time.Unix(0, s.turnAt.Load())) < turnSettle {
		return false
	}
	lines, ok := s.Screen(screenLines)
	return ok && r.TurnEndedOnScreen(lines)
}

func (s *Session) setTurn(busy bool) {
	s.turnAt.Store(time.Now().UnixNano())
	if busy {
		s.turn.Store(2)
	} else {
		s.turn.Store(1)
	}
}

func (s *Session) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.info.State == proto.StateRunning
}

// Done is closed when the process exits.
func (s *Session) Done() <-chan struct{} { return s.done }

// Write sends raw bytes to the agent.
func (s *Session) Write(b []byte) error {
	s.mu.Lock()
	proc := s.proc
	running := s.info.State == proto.StateRunning
	s.mu.Unlock()
	if proc == nil || !running {
		return errNotRunning
	}
	_, err := proc.Write(b)
	return err
}

// Subscribe returns buffered output plus a live channel, atomically, so no
// bytes are lost or duplicated between replay and live data.
func (s *Session) Subscribe() (replay []byte, ch <-chan []byte, cancel func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.nextSub
	s.nextSub++
	c := make(chan []byte, subscriberQueue)
	s.subs[id] = c
	s.redraw = true
	return s.out.Bytes(), c, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if c, ok := s.subs[id]; ok {
			delete(s.subs, id)
			close(c)
		}
	}
}

// Resize applies the window size. The first resize after an attach nudges
// the size so full-screen TUIs repaint even when the size did not change.
func (s *Session) Resize(cols, rows int) {
	if cols <= 0 || rows <= 0 {
		return
	}
	s.mu.Lock()
	proc, same, force := s.proc, s.cols == cols && s.rows == rows, s.redraw
	s.cols, s.rows, s.redraw = cols, rows, false
	running := s.info.State == proto.StateRunning
	s.mu.Unlock()
	if proc == nil || !running {
		return
	}
	if same && force && rows > 2 {
		_ = proc.Resize(cols, rows-1)
		time.Sleep(60 * time.Millisecond)
	}
	if !same || force {
		_ = proc.Resize(cols, rows)
	}
	if s.scr != nil && !same {
		s.scr.resize(cols, rows)
	}
}

func (s *Session) pump() {
	buf := make([]byte, 32*1024)
	for {
		n, err := s.proc.Read(buf)
		if n > 0 {
			chunk := append([]byte(nil), buf[:n]...)
			s.lastOutput.Store(time.Now().UnixNano())
			if s.scr != nil {
				s.scr.write(chunk)
			}
			s.mu.Lock()
			s.out.Write(chunk)
			for id, c := range s.subs {
				select {
				case c <- chunk:
				default:
					// Too slow: drop it; the client reconnects and replays.
					delete(s.subs, id)
					close(c)
				}
			}
			s.mu.Unlock()
		}
		if err != nil {
			return
		}
	}
}
