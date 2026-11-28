package sessions

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
	"time"

	"moa/core/sessions/pty"
)

func TestRing(t *testing.T) {
	r := newRing(8)
	r.Write([]byte("abc"))
	if string(r.Bytes()) != "abc" {
		t.Fatal(string(r.Bytes()))
	}
	r.Write([]byte("defgh"))
	if string(r.Bytes()) != "abcdefgh" {
		t.Fatal(string(r.Bytes()))
	}
	r.Write([]byte("ij"))
	if string(r.Bytes()) != "cdefghij" {
		t.Fatal(string(r.Bytes()))
	}
	r.Write([]byte("0123456789"))
	if string(r.Bytes()) != "23456789" {
		t.Fatal(string(r.Bytes()))
	}
	for i := 0; i < 20; i++ {
		r.Write([]byte{byte('a' + i)})
	}
	if string(r.Bytes()) != "mnopqrst" {
		t.Fatal(string(r.Bytes()))
	}
}

func TestEncodeKeys(t *testing.T) {
	b, err := EncodeKeys([]string{"down", "2", "Enter"})
	if err != nil || string(b) != "\x1b[B2\r" {
		t.Fatalf("%q %v", b, err)
	}
	if _, err := EncodeKeys([]string{"f13"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestPtyEchoAndFanout(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("ConPTY test")
	}
	proc, err := pty.Start(`C:\Windows\System32\cmd.exe`, []string{"/c", "echo moa-pty-ok"}, nil, "", 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{proc: proc, out: newRing(1 << 16), subs: map[int]chan []byte{}, done: make(chan struct{})}
	_, ch, cancel := s.Subscribe()
	defer cancel()
	go s.pump()
	code := make(chan int, 1)
	go func() { code <- proc.Wait() }()
	var got bytes.Buffer
	deadline := time.After(10 * time.Second)
	for !strings.Contains(got.String(), "moa-pty-ok") {
		select {
		case b, ok := <-ch:
			if !ok {
				t.Fatalf("channel closed, got %q", got.String())
			}
			got.Write(b)
		case <-deadline:
			t.Fatalf("timeout, got %q", got.String())
		}
	}
	select {
	case c := <-code:
		if c != 0 {
			t.Fatalf("exit %d", c)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("no exit")
	}
	proc.Close()
	if !strings.Contains(string(s.out.Bytes()), "moa-pty-ok") {
		t.Fatal("ring missing output")
	}
}
