package git

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"moa/core/sessions"
	"moa/daemon/rpc"
	"moa/proto"
)

type Module struct {
	sess *sessions.Manager
	log  *slog.Logger
}

func New(sess *sessions.Manager, log *slog.Logger) *Module {
	return &Module{sess: sess, log: log}
}

func (m *Module) Name() string { return "git" }

func (m *Module) Register(r *rpc.Router) {
	r.Handle(proto.MethodGitState, read(m, func(ctx context.Context, dir string, _ proto.GitRef) (any, error) {
		return State(ctx, dir)
	}))
	r.Handle(proto.MethodGitBranches, read(m, func(ctx context.Context, dir string, _ proto.GitRef) (any, error) {
		return Branches(ctx, dir)
	}))
	r.Handle(proto.MethodGitLog, read(m, func(ctx context.Context, dir string, p proto.GitLogParams) (any, error) {
		return Log(ctx, dir, p.Limit)
	}))

	r.Handle(proto.MethodGitStage, write(m, "stage", func(ctx context.Context, dir string, p proto.GitStage) (string, error) {
		return Stage(ctx, dir, p)
	}))
	r.Handle(proto.MethodGitDiscard, write(m, "discard", func(ctx context.Context, dir string, p proto.GitPaths) (string, error) {
		return Discard(ctx, dir, p.Paths)
	}))
	r.Handle(proto.MethodGitCommit, write(m, "commit", func(ctx context.Context, dir string, p proto.GitCommitParams) (string, error) {
		return Commit(ctx, dir, p)
	}))
	r.Handle(proto.MethodGitFetch, write(m, "fetch", func(ctx context.Context, dir string, _ proto.GitRef) (string, error) {
		return Fetch(ctx, dir)
	}))
	r.Handle(proto.MethodGitPull, write(m, "pull", func(ctx context.Context, dir string, _ proto.GitRef) (string, error) {
		return Pull(ctx, dir)
	}))
	r.Handle(proto.MethodGitPush, write(m, "push", func(ctx context.Context, dir string, _ proto.GitRef) (string, error) {
		return Push(ctx, dir)
	}))
	r.Handle(proto.MethodGitSwitch, write(m, "switch", func(ctx context.Context, dir string, p proto.GitSwitch) (string, error) {
		return Switch(ctx, dir, p)
	}))
}

// Every git request carries sessionId and nothing else in common, so the
// payload is decoded twice: once as a GitRef for the session, once as
// itself. It is a few bytes of JSON, and it keeps each request shape
// honest instead of giving them all a shared embedded struct.
func (m *Module) folder(data json.RawMessage) (string, error) {
	ref, err := rpc.Decode[proto.GitRef](data)
	if err != nil {
		return "", err
	}
	s, ok := m.sess.Get(ref.SessionID)
	if !ok {
		return "", fmt.Errorf("session %q not found", ref.SessionID)
	}
	dir := s.Ref().ProjectDir
	if dir == "" {
		return "", errors.New("this session has no project folder")
	}
	return dir, nil
}

// read wires a handler that only looks at the folder.
func read[T any](m *Module, f func(context.Context, string, T) (any, error)) rpc.Handler {
	return func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		dir, err := m.folder(data)
		if err != nil {
			return nil, err
		}
		req, err := rpc.Decode[T](data)
		if err != nil {
			return nil, err
		}
		return f(ctx, dir, req)
	}
}

// write wires a handler that changes something: it answers with the state
// afterwards, so the panel never has to ask for it in a second call, and
// with whatever git printed, which is how a refusal reaches the user in
// git's own words.
func write[T any](m *Module, what string, f func(context.Context, string, T) (string, error)) rpc.Handler {
	return func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		dir, err := m.folder(data)
		if err != nil {
			return nil, err
		}
		req, err := rpc.Decode[T](data)
		if err != nil {
			return nil, err
		}
		out, err := f(ctx, dir, req)
		if err != nil {
			m.log.Info("git."+what, "dir", dir, "err", err)
			return nil, err
		}
		m.log.Info("git."+what, "dir", dir)
		state, err := State(ctx, dir)
		if err != nil {
			return nil, err
		}
		return proto.GitDone{State: state, Output: strings.TrimSpace(out)}, nil
	}
}
