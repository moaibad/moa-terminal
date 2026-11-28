package rpc

import (
	"io"
	"log/slog"
	"testing"
)

// A handler still running when its connection closes registers its cleanup
// after Detach; it must run then instead of leaking.
func TestOnCloseAfterDetachRunsAtOnce(t *testing.T) {
	r := NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)))
	c := NewConn()
	r.Attach(c)
	before := 0
	c.OnClose(func() { before++ })
	r.Detach(c)
	if before != 1 {
		t.Fatalf("hook before detach ran %d times", before)
	}
	late := 0
	c.OnClose(func() { late++ })
	if late != 1 {
		t.Fatal("hook registered after detach did not run")
	}
}
