package sessions

import (
	"bytes"
	"context"
	"time"
)

const (
	submitMinWait = 150 * time.Millisecond
	submitQuiet   = 300 * time.Millisecond
	submitMaxWait = 2 * time.Second
)

// writeThenSubmit types a message and presses Enter separately, once the
// TUI has taken the paste in: an Enter sent with the paste can be swallowed
// while the agent is still processing it (claude turns an attached image's
// path into "[Image #1]" and dropped the Enter that came with it, seen end
// to end). It waits for the output to go quiet after the paste, bounded:
// a busy agent never goes quiet, and its TUI takes the paste at once.
func writeThenSubmit(ctx context.Context, s *Session, b []byte) error {
	// Two messages typed into one TUI at once would interleave.
	s.inputMu.Lock()
	defer s.inputMu.Unlock()
	body, ok := bytes.CutSuffix(b, []byte("\r"))
	if !ok || len(body) == 0 {
		return s.Write(b)
	}
	sent := time.Now()
	if err := s.Write(body); err != nil {
		return err
	}
	deadline := sent.Add(submitMaxWait)
	for {
		now := time.Now()
		if now.After(deadline) {
			break
		}
		if now.Sub(sent) >= submitMinWait && now.Sub(s.LastOutput()) >= submitQuiet {
			break
		}
		select {
		case <-ctx.Done():
			// The caller gave up: still submit what was typed, rather than
			// leave it sitting in the agent's input.
			return s.Write([]byte("\r"))
		case <-s.Done():
			return errNotRunning
		case <-time.After(50 * time.Millisecond):
		}
	}
	return s.Write([]byte("\r"))
}
