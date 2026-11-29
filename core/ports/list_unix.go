//go:build !windows

package ports

import (
	"context"
	"errors"
	"os/exec"
	"strconv"
	"strings"

	"moa/proto"
)

// processTable runs ps: the PTY child and what it starts are found by parent
// PID, since a shell moves jobs into process groups of their own.
func processTable(ctx context.Context) ([]proc, error) {
	out, err := exec.CommandContext(ctx, "ps", "-A", "-o", "pid=", "-o", "ppid=").Output()
	if err != nil {
		return nil, err
	}
	return parsePs(out), nil
}

// listening asks lsof only about pids (-a ANDs -p with -i), which is much
// cheaper than listing every socket on the machine.
func listening(ctx context.Context, pids map[int]bool) ([]proto.ListeningPort, error) {
	if len(pids) == 0 {
		return nil, nil
	}
	list := make([]string, 0, len(pids))
	for pid := range pids {
		list = append(list, strconv.Itoa(pid))
	}
	out, err := exec.CommandContext(ctx, "lsof", "-nP", "-w", "+c", "0", "-a",
		"-p", strings.Join(list, ","), "-iTCP", "-sTCP:LISTEN", "-F", "pctn").Output()
	if err != nil {
		// lsof exits 1 when nothing matched: no listeners, not a failure.
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 {
			return parseLsof(out), nil
		}
		return nil, err
	}
	return parseLsof(out), nil
}
