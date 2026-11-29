package pty

import (
	"slices"
	"testing"
	"time"
)

// The ports domain finds a session's dev server through the job's members,
// so the program itself must be listed while it runs and nothing after Close.
func TestJobPids(t *testing.T) {
	p, err := Start(`C:\Windows\System32\cmd.exe`, nil, nil, "", 80, 24)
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
			t.Error("process did not exit")
		}
	}()

	pids, ok := p.JobPids()
	if !ok || !slices.Contains(pids, p.Pid()) {
		t.Fatalf("JobPids = %v, %v; want it to contain %d", pids, ok, p.Pid())
	}
	p.Close()
	if pids, ok := p.JobPids(); ok || pids != nil {
		t.Fatalf("after Close: %v, %v", pids, ok)
	}
}
