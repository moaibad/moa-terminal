package ports

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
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

	// This process plays a dev server under a session whose root (the
	// agent or shell) is its parent: the root's own sockets are left out.
	root := os.Getppid()
	got, err := List(context.Background(), root, []int{root, os.Getpid()}, true)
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
	got, err = List(context.Background(), root, nil, false)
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
	// Under cmd, as a terminal tab's shell runs a dev server: the session's
	// root is the shell, the listener its child.
	cmd, err := exec.LookPath("cmd.exe")
	if err != nil {
		t.Skip("no cmd.exe")
	}
	p, err := pty.Start(cmd, []string{"/c", exe, "-test.run=^TestHelperListener$"},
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
			// The helper, cmd's child: found through the job, not cmd's.
			if l.PID != p.Pid() && l.Address == "127.0.0.1" && strings.EqualFold(filepath.Base(l.Process), filepath.Base(exe)) {
				return
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("helper's listener was never found")
}
