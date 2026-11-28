package launcher

import (
	"context"
	"os/exec"
)

// Exec prepares a background (non-PTY) child process: hidden window, clean
// env. Used for helper calls like `agy -p /usage` or `agy acp`.
func Exec(ctx context.Context, c Command, args []string, env Env, dir string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, c.Path, append(append([]string{}, c.Prefix...), args...)...)
	cmd.Env = env.List()
	cmd.Dir = dir
	hideWindow(cmd)
	return cmd
}
