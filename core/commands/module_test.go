package commands

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"moa/core/providers"
	"moa/proto"
)

type fakeLister struct {
	calls int
	err   error
}

func (f *fakeLister) ListCommands(ctx context.Context, ref providers.SessionRef) ([]proto.CommandOption, error) {
	f.calls++
	return []proto.CommandOption{{Name: "zeta"}, {Name: "help", Source: "built-in"}, {Name: ""}, {Name: "help", Source: "user"}}, f.err
}

func TestListNormalizesAndCaches(t *testing.T) {
	m := New(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	f := &fakeLister{}
	ref := providers.SessionRef{ProjectDir: `D:\p`}
	got := m.list(context.Background(), "x", f, ref)
	if len(got) != 2 || got[0] != (proto.CommandOption{Name: "help", Source: "built-in"}) || got[1].Name != "zeta" {
		t.Fatalf("got %+v", got)
	}
	m.list(context.Background(), "x", f, ref)
	if f.calls != 1 {
		t.Fatalf("calls = %d, want the cached list", f.calls)
	}
}

func TestListErrorKeepsPartialListUncached(t *testing.T) {
	m := New(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	f := &fakeLister{err: errors.New("no port")}
	ref := providers.SessionRef{ProjectDir: `D:\p`}
	if got := m.list(context.Background(), "x", f, ref); len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	m.list(context.Background(), "x", f, ref)
	if f.calls != 2 {
		t.Fatalf("calls = %d: a failed listing must not be cached", f.calls)
	}
}
