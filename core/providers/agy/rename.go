package agy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"moa/core/providers"
	"moa/core/pty"
	"moa/proto"
)

var conversationIDRe = regexp.MustCompile(`^[0-9a-fA-F-]{8,64}$`)

var (
	errHiddenDialog    = errors.New("agy showed a dialog; open the conversation and rename it there")
	errRenameInProcess = errors.New("a rename of this conversation is in progress; try again in a few seconds")
	errTitleUnchanged  = errors.New("agy did not take the new title; open the conversation and rename it there")
)

// RenameHistory uses agy's own /rename, which only its TUI has (print mode
// refuses it). An open tab gets it typed in; otherwise agy is resumed on the
// conversation in a hidden terminal just long enough to run it (verified
// 2026-11-28: the new title shows in ACP session/list). Text is only typed
// into a TUI that is idle with no menu or dialog open: Enter on a dialog
// picks its default (this once accepted agy's folder trust).
func (p *Provider) RenameHistory(ctx context.Context, projectDir, id, title string, open *providers.OpenSession) error {
	title = providers.CleanTitle(title)
	if title == "" {
		return fmt.Errorf("title is empty")
	}
	if !conversationIDRe.MatchString(id) {
		return fmt.Errorf("invalid conversation id")
	}
	if open != nil {
		if err := open.TypingBlocked(); err != nil {
			return fmt.Errorf("can't rename now: %w", err)
		}
		if err := open.Write([]byte("/rename " + title)); err != nil {
			return err
		}
		time.Sleep(400 * time.Millisecond)
		if err := open.Write([]byte("\r")); err != nil {
			return err
		}
		p.dropTitleCacheSoon()
		return p.verifyTitle(ctx, projectDir, id, title)
	}
	if err := p.renameHidden(ctx, projectDir, id, title); err != nil {
		return err
	}
	p.dropTitleCacheSoon()
	return p.verifyTitle(ctx, projectDir, id, title)
}

// renameHidden runs /rename in a hidden `agy --resume <id>`. It holds the
// conversation's rename lock so no tab resumes it meanwhile.
func (p *Provider) renameHidden(ctx context.Context, projectDir, id, title string) error {
	// agy asks to trust a folder it hasn't seen (home included), and the
	// conversation belongs to its own folder anyway.
	if st, err := os.Stat(projectDir); err != nil || !st.IsDir() {
		return fmt.Errorf("project folder not found: %s", projectDir)
	}
	unlock, err := p.lockRename(id, projectDir)
	if err != nil {
		return err
	}
	defer unlock()

	bin, err := p.deps.Resolve("agy")
	if err != nil {
		return err
	}
	args := append(append([]string{}, bin.Prefix...), "--resume", id)
	proc, err := pty.Start(bin.Path, args, p.deps.Env().List(), projectDir, 120, 32)
	if err != nil {
		return fmt.Errorf("start agy: %w", err)
	}
	screen := &outputTail{max: 32 << 10}
	readDone := make(chan struct{})
	defer stopHidden(proc, readDone)

	// Drain output (a TUI blocks when nobody reads), keep its tail to look
	// for dialogs, and note when it settles.
	var last atomic.Int64
	last.Store(time.Now().UnixNano())
	go func() {
		defer close(readDone)
		buf := make([]byte, 32*1024)
		for {
			n, err := proc.Read(buf)
			if n > 0 {
				screen.write(buf[:n])
				last.Store(time.Now().UnixNano())
			}
			if err != nil {
				return
			}
		}
	}()
	settle := func(quiet, max time.Duration) {
		end := time.Now().Add(max)
		for time.Now().Before(end) && ctx.Err() == nil {
			if time.Since(time.Unix(0, last.Load())) >= quiet {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	settle(1500*time.Millisecond, 20*time.Second)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// Nothing is answered on the user's behalf: a trust prompt or any other
	// menu ends the attempt before a key is typed.
	if screen.sawDialog() {
		return errHiddenDialog
	}
	if _, err := proc.Write([]byte("/rename " + title)); err != nil {
		return err
	}
	time.Sleep(500 * time.Millisecond)
	if _, err := proc.Write([]byte("\r")); err != nil {
		return err
	}
	settle(1500*time.Millisecond, 10*time.Second)
	return nil
}

// stopHidden kills the hidden agy and waits for it and its reader, so no
// process outlives the rename lock.
func stopHidden(proc *pty.Process, readDone <-chan struct{}) {
	proc.Kill()
	waited := make(chan struct{})
	go func() { proc.Wait(); close(waited) }()
	select {
	case <-waited:
	case <-time.After(5 * time.Second):
	}
	select {
	case <-readDone:
	case <-time.After(2 * time.Second):
	}
}

// verifyTitle re-lists until agy reports the new title. Typing can be lost
// (a draft in the input, a TUI that wasn't ready), so success is only what
// agy itself shows.
func (p *Provider) verifyTitle(ctx context.Context, projectDir, id, title string) error {
	deadline := time.Now().Add(12 * time.Second)
	for {
		p.dropTitleCache()
		ss, err := p.freshSessions(ctx, projectDir, resolveListAge)
		if err == nil {
			for _, s := range ss {
				if s.SessionID == id && sameTitle(s.Title, title) {
					return nil
				}
			}
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			if err != nil {
				return fmt.Errorf("could not check the new title: %w", err)
			}
			return errTitleUnchanged
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
	}
}

func sameTitle(got, want string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(got), " "), want)
}

// lockRename marks a conversation as being renamed by a hidden agy.
func (p *Provider) lockRename(id, projectDir string) (func(), error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, busy := p.renaming[id]; busy {
		return nil, errRenameInProcess
	}
	p.renaming[id] = normDir(projectDir)
	return func() {
		p.mu.Lock()
		delete(p.renaming, id)
		p.mu.Unlock()
	}, nil
}

// renameConflict refuses to start a TUI on a conversation a hidden agy is
// renaming: two TUIs on one conversation race each other. --continue opens
// the folder's newest conversation, so any rename in that folder counts.
func (p *Provider) renameConflict(mode proto.SessionMode, resumeID, projectDir string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch mode {
	case proto.ModeResume:
		if _, busy := p.renaming[resumeID]; busy {
			return errRenameInProcess
		}
	case proto.ModeContinue:
		dir := normDir(projectDir)
		for _, d := range p.renaming {
			if d == dir {
				return errRenameInProcess
			}
		}
	}
	return nil
}

// outputTail keeps the last max bytes of the hidden TUI's output and
// remembers whether a dialog was ever on screen: one that flashed by while
// agy started still means it was not in a plain, typeable state.
type outputTail struct {
	mu     sync.Mutex
	max    int
	buf    []byte
	dialog bool
}

func (t *outputTail) write(b []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, b...)
	if over := len(t.buf) - t.max; over > 0 {
		t.buf = append(t.buf[:0:0], t.buf[over:]...)
	}
	if !t.dialog && providers.DialogShown(t.buf) {
		t.dialog = true
	}
}

func (t *outputTail) sawDialog() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.dialog || providers.DialogShown(t.buf)
}
