package agy

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"moa/core/providers"
	"moa/core/pty"
)

var conversationIDRe = regexp.MustCompile(`^[0-9a-fA-F-]{8,64}$`)

// RenameHistory uses agy's own /rename, which only its TUI has (print mode
// refuses it). An open tab gets it typed in; otherwise agy is resumed on the
// conversation in a hidden terminal just long enough to run it (verified
// 2026-11-28: the new title shows in ACP session/list).
func (p *Provider) RenameHistory(ctx context.Context, projectDir, id, title string, open *providers.OpenSession) error {
	title = strings.TrimSpace(strings.ReplaceAll(title, "\n", " "))
	if title == "" {
		return fmt.Errorf("title is empty")
	}
	if !conversationIDRe.MatchString(id) {
		return fmt.Errorf("invalid conversation id")
	}
	defer p.dropTitleCache()
	if open != nil {
		if err := open.Write([]byte("/rename " + title)); err != nil {
			return err
		}
		time.Sleep(400 * time.Millisecond)
		return open.Write([]byte("\r"))
	}

	bin, err := p.deps.Resolve("agy")
	if err != nil {
		return err
	}
	dir := projectDir
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		dir, _ = os.UserHomeDir()
	}
	args := append(append([]string{}, bin.Prefix...), "--resume", id)
	proc, err := pty.Start(bin.Path, args, p.deps.Env().List(), dir, 120, 32)
	if err != nil {
		return fmt.Errorf("start agy: %w", err)
	}
	defer proc.Kill()

	// Drain output (a TUI blocks when nobody reads) and note when it settles.
	var last atomic.Int64
	last.Store(time.Now().UnixNano())
	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, err := proc.Read(buf)
			if n > 0 {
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
