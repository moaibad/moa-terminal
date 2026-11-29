// Package pty runs one program attached to a pseudo-terminal (ConPTY on
// Windows) and makes sure its whole process tree can be killed.
package pty

import (
	"errors"
	"os/exec"
	"sync"

	gopty "github.com/aymanbagabas/go-pty"
)

// ErrClosed is returned by Write after the terminal was closed.
var ErrClosed = errors.New("terminal is closed")

type Process struct {
	pty     gopty.Pty
	cmd     *gopty.Cmd
	treeErr error

	// mu guards closed and tree: after Close the pseudoconsole and job
	// handles are freed (and may be reused by Windows), so nothing may touch
	// them any more.
	mu     sync.Mutex
	closed bool
	tree   processTree
}

// Start launches path+args in dir with env, sized cols x rows.
func Start(path string, args, env []string, dir string, cols, rows int) (*Process, error) {
	p, err := gopty.New()
	if err != nil {
		return nil, err
	}
	if cols > 0 && rows > 0 {
		_ = p.Resize(cols, rows)
	}
	c := p.Command(path, args...)
	c.Env = env
	c.Dir = dir
	if err := c.Start(); err != nil {
		_ = p.Close()
		return nil, err
	}
	pr := &Process{pty: p, cmd: c}
	// Put the tree in a job right away so children the agent spawns (shells,
	// MCP servers, dev servers) die with the session instead of lingering.
	pr.tree, pr.treeErr = newProcessTree(c.Process.Pid)
	return pr, nil
}

// TreeError reports why the process could not be put in its own job (its
// children may then outlive a kill). The session still runs.
func (p *Process) TreeError() error { return p.treeErr }

func (p *Process) Read(b []byte) (int, error) { return p.pty.Read(b) }

func (p *Process) Write(b []byte) (int, error) {
	if p.isClosed() {
		return 0, ErrClosed
	}
	return p.pty.Write(b)
}

// Resize is a no-op after Close: the pseudoconsole handle is gone by then.
func (p *Process) Resize(cols, rows int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	return p.pty.Resize(cols, rows)
}

func (p *Process) Pid() int { return p.cmd.Process.Pid }

// JobPids lists every process in the session's job: the program and all it
// started, including children whose parent already exited (a dev server
// started with "npm run dev" outlives npm's shim). ok is false where there
// is no job (other OSes, or creating it failed) and after Close; callers
// then walk the tree down from Pid.
func (p *Process) JobPids() (pids []int, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, false
	}
	return p.tree.pids()
}

func (p *Process) isClosed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

// Wait blocks until the program exits and returns its exit code.
func (p *Process) Wait() int {
	err := p.cmd.Wait()
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	if p.cmd.ProcessState != nil {
		return p.cmd.ProcessState.ExitCode()
	}
	return -1
}

// Kill terminates the whole process tree and closes the terminal.
func (p *Process) Kill() {
	p.mu.Lock()
	if !p.closed {
		p.tree.kill()
	}
	p.mu.Unlock()
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
	p.Close()
}

// Close releases the pseudo-terminal (reads then return EOF).
func (p *Process) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	p.closed = true
	_ = p.pty.Close()
	p.tree.close()
}
