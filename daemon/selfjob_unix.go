//go:build !windows

package daemon

// JoinKillOnCloseJob does nothing on Unix: there is no job object, and no
// other kernel facility that kills a whole descendant tree when a process
// dies however it dies.
//
// What covers the normal cases instead: every PTY session is its own process
// group (core/pty), and the daemon kills those groups when it shuts down. So
// a quit, a SIGTERM or a panic still takes the agents with it. Only a
// SIGKILL of the daemon — which runs no cleanup by definition — can leave an
// agent behind; it keeps its own terminal and exits when the user ends it.
func JoinKillOnCloseJob() {}
