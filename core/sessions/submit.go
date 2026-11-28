package sessions

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"time"
)

const (
	submitMinWait = 150 * time.Millisecond
	submitQuiet   = 300 * time.Millisecond
	submitMaxWait = 2 * time.Second
	// inputWait bounds waiting for an earlier message to finish typing, and
	// inputTimeout the whole typing of one message: a write into a TUI that
	// doesn't read its input blocks, and the chat bar used to wait on it
	// forever (a message stuck as "pending" with nothing on the agent's
	// screen, seen with claude and opencode).
	inputWait    = 10 * time.Second
	inputTimeout = 10 * time.Second
)

var (
	errInputBusy      = errors.New("the previous message is still being typed into the agent; try again in a moment")
	errInputStuck     = errors.New("the agent isn't taking input right now; your message is back in the box")
	errDialogOnScreen = errors.New("a menu or dialog is open in the agent's terminal: answer it there first (Enter would pick its default)")
	errNoInputBox     = errors.New("the agent's input box isn't on its screen (a panel or menu is open, or it is still starting): close it in the terminal with Esc, then send again")
)

// writeThenSubmit types a message and presses Enter separately, once the
// TUI has taken the paste in: an Enter sent with the paste can be swallowed
// while the agent is still processing it (claude turns an attached image's
// path into "[Image #1]" and dropped the Enter that came with it, seen end
// to end). It waits for the output to go quiet after the paste, bounded:
// a busy agent never goes quiet, and its TUI takes the paste at once.
func writeThenSubmit(ctx context.Context, s *Session, b []byte, log *slog.Logger) error {
	// One message at a time per TUI (two would interleave), but never wait
	// for the lock forever.
	deadline := time.Now().Add(inputWait)
	for !s.inputMu.TryLock() {
		if time.Now().After(deadline) {
			return errInputBusy
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	start := time.Now()
	done := make(chan error, 1)
	// The typing runs on its own and keeps the lock until it ends, so a
	// blocked write can't be overtaken by the next message.
	go func() {
		defer s.inputMu.Unlock()
		done <- typeAndSubmit(s, b)
	}()
	select {
	case err := <-done:
		if took := time.Since(start); took > 3*time.Second && log != nil {
			log.Info("slow input", "session", s.Info().ID, "took", took.Round(time.Millisecond))
		}
		return err
	case <-time.After(inputTimeout):
		if log != nil {
			log.Warn("input stuck: the agent is not reading its terminal input", "session", s.Info().ID)
		}
		return errInputStuck
	}
}

func typeAndSubmit(s *Session, b []byte) error {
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
		case <-s.Done():
			return errNotRunning
		case <-time.After(50 * time.Millisecond):
		}
	}
	return s.Write([]byte("\r"))
}
