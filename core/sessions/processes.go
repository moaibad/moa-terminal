package sessions

import "moa/proto"

// Pid is the agent's or shell's process id, 0 when it is not running (the
// ports domain then has nothing to look for).
func (s *Session) Pid() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.proc == nil || s.info.State != proto.StateRunning {
		return 0
	}
	return s.proc.Pid()
}

// JobPids lists every process the session runs, as pty.Process.JobPids
// does: ok is false where there is no job, and callers walk down from Pid.
func (s *Session) JobPids() (pids []int, ok bool) {
	s.mu.Lock()
	proc, running := s.proc, s.info.State == proto.StateRunning
	s.mu.Unlock()
	if proc == nil || !running {
		return nil, false
	}
	return proc.JobPids()
}
