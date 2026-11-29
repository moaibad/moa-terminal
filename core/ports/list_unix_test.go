//go:build !windows

package ports

import (
	"context"
	"net"
	"os"
	"os/exec"
	"testing"
)

func TestListOwnListener(t *testing.T) {
	if _, err := exec.LookPath("lsof"); err != nil {
		t.Skip("lsof not installed")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	// This process plays a dev server under a session whose root (the agent
	// or shell) is its parent: the root's own sockets are left out, so the
	// test's own pid can't be the root. Found through ps, not a job list.
	got, err := List(context.Background(), os.Getppid(), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range got {
		if l.Port == port && l.PID == os.Getpid() && l.Address == "127.0.0.1" {
			return
		}
	}
	t.Fatalf("port %d not in %+v", port, got)
}
