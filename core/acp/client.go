// Package acp is a minimal Agent Client Protocol client (JSON-RPC 2.0 over a
// child process's stdio). moa only uses the read side: list sessions and
// replay a session's history. It never sends prompts through ACP, so the
// agent's own TUI stays the single place where work happens.
package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"sync"
	"time"

	"moa/core/launcher"
)

// Starter launches the ACP process (e.g. `agy acp`) with pipes attached.
type Starter func(ctx context.Context) (*exec.Cmd, error)

type Client struct {
	start Starter
	log   *slog.Logger
	idle  time.Duration

	mu      sync.Mutex
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	nextID  int
	pending map[int]chan rpcMsg
	// collectors receive session/update notifications for a session id.
	collectors map[string]func(json.RawMessage)
	lastUse    time.Time
	stopTimer  *time.Timer
	exited     chan struct{}

	callMu sync.Mutex // one high-level call at a time: loads stream notifications
}

type rpcMsg struct {
	ID     *int            `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// New creates a lazy client; the process starts on first use and stops after
// idle (it can hold a few hundred MB, so don't keep it around).
func New(start Starter, log *slog.Logger, idle time.Duration) *Client {
	return &Client{start: start, log: log, idle: idle}
}

func (c *Client) ensure(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastUse = time.Now()
	if c.cmd != nil {
		return nil
	}
	cmd, err := c.start(context.Background())
	if err != nil {
		return err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	// In a kill-on-close job, so whatever `agy acp` spawns dies with it.
	if err := launcher.Start(cmd); err != nil {
		return fmt.Errorf("acp start: %w", err)
	}
	c.cmd, c.stdin = cmd, stdin
	c.pending = map[int]chan rpcMsg{}
	c.collectors = map[string]func(json.RawMessage){}
	c.exited = make(chan struct{})
	go c.readLoop(cmd, stdout, c.exited)
	go func(cmd *exec.Cmd) {
		_ = cmd.Wait()
		c.mu.Lock()
		if c.cmd == cmd {
			c.killLocked()
		}
		c.mu.Unlock()
	}(cmd)
	c.scheduleStopLocked()

	c.mu.Unlock()
	_, err = c.call(ctx, "initialize", map[string]any{
		"protocolVersion":    1,
		"clientCapabilities": map[string]any{"fs": map[string]bool{"readTextFile": false, "writeTextFile": false}, "terminal": false},
	})
	c.mu.Lock()
	if err != nil {
		c.killLocked()
		return fmt.Errorf("acp initialize: %w", err)
	}
	return nil
}

func (c *Client) scheduleStopLocked() {
	if c.idle <= 0 {
		return // caller closes explicitly
	}
	if c.stopTimer != nil {
		c.stopTimer.Stop()
	}
	c.stopTimer = time.AfterFunc(c.idle, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.cmd != nil && time.Since(c.lastUse) >= c.idle {
			c.killLocked()
		} else if c.cmd != nil {
			c.scheduleStopLocked()
		}
	})
}

// killLocked stops the process and fails every call still waiting on it
// right away: once c.cmd is cleared the Wait goroutine no longer sees this
// process as current, so nothing else would close them.
func (c *Client) killLocked() {
	if c.stdin != nil {
		_ = c.stdin.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		_ = launcher.KillTree(c.cmd)
	}
	for _, ch := range c.pending {
		close(ch)
	}
	c.cmd, c.stdin, c.pending, c.collectors = nil, nil, nil, nil
}

// Close stops the ACP process.
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.killLocked()
}

// readLoop dispatches the agent's messages. Once it stops (pipe closed, or a
// line over the size limit) nothing can answer calls any more, so the client
// is marked dead and the next call starts a fresh process.
func (c *Client) readLoop(cmd *exec.Cmd, r io.Reader, done chan struct{}) {
	defer close(done)
	defer func() {
		c.mu.Lock()
		if c.cmd == cmd {
			c.killLocked()
		}
		c.mu.Unlock()
	}()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var m rpcMsg
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			continue
		}
		c.mu.Lock()
		switch {
		case m.ID != nil && m.Method == "":
			if ch, ok := c.pending[*m.ID]; ok {
				delete(c.pending, *m.ID)
				ch <- m
			}
			c.mu.Unlock()
		case m.Method == "session/update":
			var p struct {
				SessionID string          `json:"sessionId"`
				Update    json.RawMessage `json:"update"`
			}
			_ = json.Unmarshal(m.Params, &p)
			f := c.collectors[p.SessionID]
			c.mu.Unlock()
			if f != nil {
				f(p.Update)
			}
		case m.ID != nil && m.Method != "":
			// A request from the agent (permission, fs). We never asked for
			// anything that needs it; refuse so the agent does not hang.
			// Logged: a refusal is silent otherwise, and which method the
			// agent asked for is the only hint that a load is missing
			// something moa could serve.
			id, method := *m.ID, m.Method
			c.mu.Unlock()
			if c.log != nil {
				c.log.Debug("acp request refused", "method", method)
			}
			c.write(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": -32601, "message": "not supported by moa"}})
		default:
			c.mu.Unlock()
		}
	}
}

func (c *Client) write(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	c.mu.Lock()
	w := c.stdin
	c.mu.Unlock()
	if w == nil {
		return errors.New("acp not running")
	}
	_, err = w.Write(append(b, '\n'))
	return err
}

func (c *Client) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	if c.pending == nil {
		c.mu.Unlock()
		return nil, errors.New("acp not running")
	}
	c.nextID++
	id := c.nextID
	ch := make(chan rpcMsg, 1)
	c.pending[id] = ch
	c.mu.Unlock()
	if err := c.write(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
		return nil, err
	}
	select {
	case m, ok := <-ch:
		if !ok {
			return nil, errors.New("acp process exited")
		}
		if m.Error != nil {
			return nil, fmt.Errorf("acp %s: %s", method, m.Error.Message)
		}
		return m.Result, nil
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
		return nil, ctx.Err()
	}
}

// OneShotLoad loads a session in a fresh ACP process and stops it. A
// long-lived ACP server caches a loaded conversation and does not stream the
// TUI's later turns, so each refresh needs a new process (verified
// 2026-11-28). Killing the process does not cancel the conversation.
func OneShotLoad(ctx context.Context, start Starter, log *slog.Logger, sessionID, cwd string) ([]json.RawMessage, error) {
	c := New(start, log, 0)
	defer c.Close()
	return c.LoadSession(ctx, sessionID, cwd)
}

// OneShotList lists sessions from a fresh ACP process (titles changed in the
// TUI, e.g. by /rename, are not seen by a long-lived one).
func OneShotList(ctx context.Context, start Starter, log *slog.Logger, cwd string) ([]SessionInfo, error) {
	c := New(start, log, 0)
	defer c.Close()
	return c.ListSessions(ctx, cwd)
}

// SessionInfo is one entry of session/list.
type SessionInfo struct {
	SessionID string `json:"sessionId"`
	Cwd       string `json:"cwd"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updatedAt"`
}

// ListSessions returns all sessions the agent knows (agy ignores cwd filters).
func (c *Client) ListSessions(ctx context.Context, cwd string) ([]SessionInfo, error) {
	c.callMu.Lock()
	defer c.callMu.Unlock()
	if err := c.ensure(ctx); err != nil {
		return nil, err
	}
	res, err := c.call(ctx, "session/list", map[string]any{"cwd": cwd})
	if err != nil {
		return nil, err
	}
	var out struct {
		Sessions []SessionInfo `json:"sessions"`
	}
	if err := json.Unmarshal(res, &out); err != nil {
		return nil, err
	}
	return out.Sessions, nil
}

// LoadSession replays a session's history and returns the raw updates in
// order. Updates may trail the response slightly, so we wait for a short
// quiet period after it.
func (c *Client) LoadSession(ctx context.Context, sessionID, cwd string) ([]json.RawMessage, error) {
	c.callMu.Lock()
	defer c.callMu.Unlock()
	if err := c.ensure(ctx); err != nil {
		return nil, err
	}
	var (
		mu      sync.Mutex
		updates []json.RawMessage
		last    = time.Now()
	)
	c.mu.Lock()
	if c.collectors == nil { // the process died right after starting
		c.mu.Unlock()
		return nil, errors.New("acp process exited")
	}
	c.collectors[sessionID] = func(u json.RawMessage) {
		mu.Lock()
		updates = append(updates, append(json.RawMessage(nil), u...))
		last = time.Now()
		mu.Unlock()
	}
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		if c.collectors != nil {
			delete(c.collectors, sessionID)
		}
		c.mu.Unlock()
	}()
	if _, err := c.call(ctx, "session/load", map[string]any{"sessionId": sessionID, "cwd": cwd, "mcpServers": []any{}}); err != nil {
		return nil, err
	}
	// Never send session/close here: agy treats it as "stop this
	// conversation" and cancels the turn the TUI is running (seen in agy's
	// log as ForceStopCascadeTree). Callers that need fresh data use a
	// one-shot client instead (see OneShotLoad).
	for {
		mu.Lock()
		quiet := time.Since(last)
		mu.Unlock()
		if quiet >= 250*time.Millisecond {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	mu.Lock()
	defer mu.Unlock()
	return updates, nil
}
