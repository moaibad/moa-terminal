package sessions

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"moa/core/providers"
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
	// screenLines is how much of the drawn screen the checks read: enough
	// for claude's input box holding a few wrapped lines of typed text.
	screenLines = 48
	// tailBytes is the raw output read when the screen can't be.
	tailBytes = 16 << 10
)

var (
	errInputBusy      = errors.New("the previous message is still being typed into the agent; try again in a moment")
	errInputStuck     = errors.New("the agent isn't taking input right now; your message is back in the box")
	errDialogOnScreen = errors.New("a menu or dialog is open in the agent's terminal: answer it there first (Enter would pick its default)")
	errNoInputBox     = errors.New("the agent's input box isn't on its screen (a panel or menu is open, or it is still starting): close it in the terminal with Esc, then send again")
	errDialogAppeared = errors.New("a menu or dialog opened while your message was being typed, so Enter was not pressed: the message was NOT sent. Answer it in the terminal; the typed text may still be in the agent's input box there")
)

// screenBlocks says why typing into the tab now is unsafe, or nil. claude
// draws its input box and replaces it with every menu, dialog and panel, so
// for it the box alone decides: footer markers missed panels taller than the
// terminal, and they misread the agent's own text ("press Enter to …") as a
// menu. Other agents are checked for menu markers. When the daemon's screen
// can't be read (its emulator failed), the raw output is checked instead of
// nothing.
//
// typed is set for the check right before Enter: what was just typed may
// have opened the input's completion popup (a slash command), which is not
// a dialog to protect.
func screenBlocks(s *Session, typed bool) error {
	lines, ok := s.Screen(screenLines)
	if !ok {
		if providers.DialogShown(s.Tail(tailBytes)) {
			return errDialogOnScreen
		}
		return nil
	}
	if box := providers.InputBoxCheck(s.provider); box != nil {
		if !box(lines) {
			return errNoInputBox
		}
		return nil
	}
	if providers.DialogOnScreen(lines) && !(typed && providers.CompletionOnScreen(lines)) {
		return errDialogOnScreen
	}
	return nil
}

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
	// Set when the caller has given up (and handed the text back to the
	// user): a write that unblocks later must not press Enter, or the
	// message would be sent behind the user's back and sent again by them.
	var abandoned atomic.Bool
	// The typing runs on its own and keeps the lock until it ends, so a
	// blocked write can't be overtaken by the next message.
	go func() {
		defer s.inputMu.Unlock()
		done <- typeAndSubmit(s, b, &abandoned)
	}()
	select {
	case err := <-done:
		if took := time.Since(start); took > 3*time.Second && log != nil {
			log.Info("slow input", "session", s.Info().ID, "took", took.Round(time.Millisecond))
		}
		return err
	case <-time.After(inputTimeout):
		abandoned.Store(true)
		if log != nil {
			log.Warn("input stuck: the agent is not reading its terminal input", "session", s.Info().ID)
		}
		return errInputStuck
	}
}

// typeAndSubmit checks the screen once it is this message's turn (an
// earlier message or the agent may have opened a menu meanwhile), pastes,
// and checks again right before Enter: a permission dialog that opened
// while the paste settled would take that Enter as "Yes".
func typeAndSubmit(s *Session, b []byte, abandoned *atomic.Bool) error {
	if err := screenBlocks(s, false); err != nil {
		return err
	}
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
	if abandoned.Load() {
		return errInputStuck
	}
	if err := screenBlocks(s, true); err != nil {
		return errDialogAppeared
	}
	return s.Write([]byte("\r"))
}

// WithInputLock runs fn while no message is being typed into s, waiting
// for one at most inputWait: keys of a structured answer interleaved with a
// message's paste would garble both.
func (s *Session) WithInputLock(ctx context.Context, fn func() error) error {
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
	defer s.inputMu.Unlock()
	return fn()
}

// InputBoxVisible reports whether the agent's own input box is on screen
// now; known is false when its provider can't tell or the screen can't be
// read.
func (s *Session) InputBoxVisible() (visible, known bool) {
	box := providers.InputBoxCheck(s.provider)
	if box == nil {
		return false, false
	}
	lines, ok := s.Screen(screenLines)
	if !ok {
		return false, false
	}
	return box(lines), true
}
