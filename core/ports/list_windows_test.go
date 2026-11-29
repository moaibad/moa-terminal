package ports

import (
	"context"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"moa/core/pty"
	"moa/proto"
)

func findPort(ls []proto.ListeningPort, port int) (proto.ListeningPort, bool) {
	for _, l := range ls {
		if l.Port == port {
			return l, true
		}
	}
	return proto.ListeningPort{}, false
}

func TestListOwnListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	got, err := List(context.Background(), os.Getpid(), []int{os.Getpid()}, true)
	if err != nil {
		t.Fatal(err)
	}
	l, ok := findPort(got, port)
	if !ok {
		t.Fatalf("port %d not in %+v", port, got)
	}
	if l.PID != os.Getpid() || l.Address != "127.0.0.1" || !strings.HasSuffix(strings.ToLower(l.Process), ".exe") {
		t.Fatalf("got %+v", l)
	}
	// Without a job the tree walk from our own PID must find it too.
	got, err = List(context.Background(), os.Getpid(), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := findPort(got, port); !ok {
		t.Fatalf("tree walk: port %d not in %+v", port, got)
	}
}

const helperEnv = "MOA_PORTS_TEST_LISTENER"

// TestHelperListener is not a test: run as a child by TestListJobChild, it
// plays a dev server started inside a session.
func TestHelperListener(t *testing.T) {
	if os.Getenv(helperEnv) != "1" {
		t.Skip("helper process only")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.Exit(1)
	}
	defer ln.Close()
	time.Sleep(30 * time.Second)
}

// The real path: a listener in a child process placed in a session's job is
// found through the job's member list.
func TestListJobChild(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p, err := pty.Start(exe, []string{"-test.run=^TestHelperListener$"},
		append(os.Environ(), helperEnv+"=1"), "", 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.TreeError(); err != nil {
		t.Skipf("no job: %v", err)
	}
	go func() {
		buf := make([]byte, 4096)
		for {
			if _, err := p.Read(buf); err != nil {
				return
			}
		}
	}()
	done := make(chan int, 1)
	go func() { done <- p.Wait() }()
	defer func() {
		p.Kill()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Error("helper did not exit")
		}
	}()

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		job, ok := p.JobPids()
		if !ok {
			t.Fatal("no job pids")
		}
		got, err := List(context.Background(), p.Pid(), job, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range got {
			if l.PID == p.Pid() && l.Address == "127.0.0.1" {
				return
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("helper's listener was never found")
}
