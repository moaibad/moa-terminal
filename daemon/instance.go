package daemon

import "errors"

// ErrRunning means another daemon already holds the lock for this moa home.
var ErrRunning = errors.New("another daemon already serves this moa home")

// AcquireInstance takes the single-instance lock for the moa home whose
// state folder is stateDir. A ping of daemon.json alone is not enough: two
// daemons starting at once both see no daemon, and a busy daemon that misses
// a ping would be replaced. The lock is held until release or process exit
// (a crash included, so a dead daemon never blocks the next one).
func AcquireInstance(stateDir string) (release func(), err error) {
	return acquireInstance(stateDir)
}
