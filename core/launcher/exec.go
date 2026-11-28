package launcher

import (
	"context"
	"os/exec"
	"time"
)

// helperWaitDelay bounds how long Wait keeps collecting a helper's output
// after it exited or was cancelled: a grandchild that inherited the stdout
// pipe would otherwise keep cmd.Run blocked forever.
const helperWaitDelay = 3 * time.Second

// Exec prepares a background (non-PTY) child process: hidden window, clean
// env. Used for helper calls like `agy -p /usage` or `agy acp`. When ctx is
// done the helper's whole process tree is killed, not just the root.
func Exec(ctx context.Context, c Command, args []string, env Env, dir string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, c.Path, append(append([]string{}, c.Prefix...), args...)...)
	cmd.Env = env.List()
	cmd.Dir = dir
	hideWindow(cmd)
	cmd.WaitDelay = helperWaitDelay
	cmd.Cancel = func() error { return KillTree(cmd) }
	return cmd
}

// Start starts a cmd from Exec inside its own kill-on-close job (Windows), so
// whatever the helper spawns dies with it — when it exits, is killed with
// KillTree, or the daemon goes away. Use it instead of cmd.Start.
func Start(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	contain(cmd)
	return nil
}

// Run is Start followed by Wait.
func Run(cmd *exec.Cmd) error {
	if err := Start(cmd); err != nil {
		return err
	}
	return cmd.Wait()
}

// KillTree kills a started helper and every process it started.
func KillTree(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	killTree(cmd)
	return cmd.Process.Kill()
}
