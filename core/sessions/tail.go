package sessions

import "sync"

// Tail returns up to n of the most recent output bytes, so a provider can
// check what the screen shows before typing into it.
func (s *Session) Tail(n int) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.out == nil {
		return nil
	}
	return s.out.tail(n)
}

// tail copies only the last n bytes; Bytes would copy the whole buffer.
func (r *ring) tail(n int) []byte {
	if n > r.n {
		n = r.n
	}
	if n <= 0 {
		return nil
	}
	out := make([]byte, n)
	from := (r.start + r.n - n) % r.size
	k := copy(out, r.buf[from:min(r.size, from+n)])
	copy(out[k:], r.buf[:n-k])
	return out
}

// resolveMu makes "is this conversation free? then bind it" atomic across
// resolve loops, so two tabs resolving at the same moment can't both bind
// one conversation.
var resolveMu sync.Mutex

// takenAgentIDs lists the agent session ids other running tabs are bound to.
func (m *Manager) takenAgentIDs(self *Session) map[string]bool {
	taken := map[string]bool{}
	for _, o := range m.List() {
		if o == self || !o.Running() {
			continue
		}
		if id := o.Info().AgentSessionID; id != "" {
			taken[id] = true
		}
	}
	return taken
}
