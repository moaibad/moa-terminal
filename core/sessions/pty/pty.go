// Package pty runs one program attached to a pseudo-terminal (ConPTY on
// Windows) and makes sure its whole process tree can be killed.
package pty

import (
	"errors"
	"os/exec"
	"sync"

	gopty "github.com/aymanbagabas/go-pty"
)

type Process struct {
	pty  gopty.Pty
	cmd  *gopty.Cmd
	tree processTree

	closeOnce sync.Once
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
	pr.tree = newProcessTree(c.Process.Pid)
	return pr, nil
}

func (p *Process) Read(b []byte) (int, error)  { return p.pty.Read(b) }
func (p *Process) Write(b []byte) (int, error) { return p.pty.Write(b) }
func (p *Process) Resize(cols, rows int) error  { return p.pty.Resize(cols, rows) }
func (p *Process) Pid() int                     { return p.cmd.Process.Pid }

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
	p.tree.kill()
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
	p.Close()
}

// Close releases the pseudo-terminal (reads then return EOF).
func (p *Process) Close() {
	p.closeOnce.Do(func() {
		_ = p.pty.Close()
		p.tree.close()
	})
}
