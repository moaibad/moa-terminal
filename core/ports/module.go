// Package ports lists the TCP ports a session's processes listen on, so the
// window's Browser pane can preview a dev server the session started.
package ports

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"moa/core/sessions"
	"moa/daemon/rpc"
	"moa/proto"
)

// lookupTimeout bounds one listing: the window asks every 2 s while the
// Browser pane shows, so a stuck ps/lsof must not pile up requests.
const lookupTimeout = 3 * time.Second

var errNotFound = errors.New("session not found")

type Module struct {
	sess *sessions.Manager
}

func New(sess *sessions.Manager) *Module { return &Module{sess: sess} }

func (m *Module) Name() string { return "ports" }

func (m *Module) Register(r *rpc.Router) {
	r.Handle("ports.list", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.PortsList](data)
		if err != nil {
			return nil, err
		}
		s, ok := m.sess.Get(req.SessionID)
		if !ok {
			return nil, errNotFound
		}
		root := s.Pid()
		if root == 0 {
			return []proto.ListeningPort{}, nil
		}
		job, hasJob := s.JobPids()
		ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
		defer cancel()
		return List(ctx, root, job, hasJob)
	})
}

// List returns the ports listened on by the process tree rooted at root
// (or, when hasJob, by the processes in job), sorted and one per port.
func List(ctx context.Context, root int, job []int, hasJob bool) ([]proto.ListeningPort, error) {
	pids := map[int]bool{}
	if hasJob {
		for _, pid := range job {
			pids[pid] = true
		}
		pids[root] = true
	} else {
		procs, err := processTable(ctx)
		if err != nil {
			return nil, err
		}
		pids = descendants(root, procs)
	}
	ls, err := listening(ctx, pids)
	if err != nil {
		return nil, err
	}
	return merge(dropAgent(ls, root), pids), nil
}
