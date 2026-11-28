package sessions

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"moa/proto"
)

// removeWait is how long Remove waits for a killed agent to exit, per try.
var removeWait = 3 * time.Second

// Remove kills (if needed) and forgets a session. Its state folder (and,
// for the caller, its transcript) is only deleted once the agent is gone:
// a still running agent would write them back or fail on them.
func (m *Manager) Remove(id string) error {
	s, ok := m.Get(id)
	if !ok {
		return nil
	}
	if !waitClosed(s.done, 0) {
		_ = m.Kill(id)
		if !waitClosed(s.done, removeWait) {
			// The first kill already terminated the job and closed it; kill
			// the root again in case it was stuck and give it more time.
			m.log.Warn("session did not exit after kill, forcing", "id", id)
			_ = m.Kill(id)
			if !waitClosed(s.done, 2*removeWait) {
				return fmt.Errorf("the agent did not stop; try closing the tab again")
			}
		}
	}
	m.mu.Lock()
	delete(m.sessions, id)
	for i, x := range m.order {
		if x == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	m.mu.Unlock()
	m.emitMu.Lock()
	already := s.removed
	s.removed = true
	if !already {
		m.emit("session.removed", proto.SessionRef{ID: id})
	}
	m.emitMu.Unlock()
	if already {
		return nil
	}
	m.reg.Forget(id)
	if err := os.RemoveAll(m.cfg.Paths().SessionState(id)); err != nil {
		m.log.Warn("remove session state", "id", id, "err", err)
	}
	return nil
}

// emitUpdated announces a session change unless the session was removed:
// a late title/model poll must not bring a closed tab back in the UI.
// Holding emitMu also keeps updates in the order their info was read.
func (m *Manager) emitUpdated(s *Session) {
	m.emitMu.Lock()
	defer m.emitMu.Unlock()
	if !s.removed {
		m.emit("session.updated", s.Info())
	}
}

func waitClosed(ch <-chan struct{}, d time.Duration) bool {
	if d <= 0 {
		select {
		case <-ch:
			return true
		default:
			return false
		}
	}
	select {
	case <-ch:
		return true
	case <-time.After(d):
		return false
	}
}

// CleanStaleState deletes per-session folders that no session owns. Call it
// at daemon start, before serving: the agents of an earlier daemon died with
// its job, so every folder left then is stale.
func (m *Manager) CleanStaleState() {
	dir := filepath.Dir(m.cfg.Paths().SessionState("x"))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if _, ok := m.Get(e.Name()); ok {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			m.log.Warn("remove stale session state", "dir", e.Name(), "err", err)
		}
	}
}
