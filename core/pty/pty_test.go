package pty

import (
	"errors"
	"runtime"
	"testing"
	"time"
)

// After Kill the pseudoconsole is freed while the session may still show as
// running for a moment; a late resize or keystroke must not touch it.
func TestResizeAndWriteAfterKill(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("ConPTY test")
	}
	p, err := Start(`C:\Windows\System32\cmd.exe`, nil, nil, "", 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.TreeError(); err != nil {
		t.Logf("job: %v", err)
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
	p.Kill()
	if err := p.Resize(100, 30); err != nil {
		t.Fatalf("resize after kill: %v", err)
	}
	if _, err := p.Write([]byte("x")); !errors.Is(err, ErrClosed) {
		t.Fatalf("write after kill: %v", err)
	}
	p.Kill() // a second kill must not reuse the closed job handle
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("process did not exit")
	}
}
