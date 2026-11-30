package discord

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

func TestFrameRoundTrip(t *testing.T) {
	var b bytes.Buffer
	if err := writeFrame(&b, opFrame, []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	raw := b.Bytes()
	if op := binary.LittleEndian.Uint32(raw[0:4]); op != opFrame {
		t.Fatalf("op = %d", op)
	}
	if n := binary.LittleEndian.Uint32(raw[4:8]); n != 7 {
		t.Fatalf("length = %d", n)
	}
	op, p, err := readFrame(&b)
	if err != nil || op != opFrame || string(p) != `{"a":1}` {
		t.Fatalf("readFrame = %d %q %v", op, p, err)
	}
}

func TestReadFrameRejectsHugeLength(t *testing.T) {
	head := make([]byte, 8)
	binary.LittleEndian.PutUint32(head[4:8], maxFrame+1)
	if _, _, err := readFrame(bytes.NewReader(head)); err == nil {
		t.Fatal("a frame over maxFrame was accepted")
	}
}

// fakeDiscord answers like the Discord app on one end of a pipe.
type fakeDiscord struct {
	t    *testing.T
	conn net.Conn
}

func newFake(t *testing.T) (*fakeDiscord, net.Conn) {
	a, b := net.Pipe()
	t.Cleanup(func() { a.Close(); b.Close() })
	return &fakeDiscord{t: t, conn: a}, b
}

func (f *fakeDiscord) read() (uint32, map[string]any) {
	f.t.Helper()
	_ = f.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	op, p, err := readFrame(f.conn)
	if err != nil {
		f.t.Fatalf("fake discord read: %v", err)
	}
	var m map[string]any
	_ = json.Unmarshal(p, &m)
	return op, m
}

func (f *fakeDiscord) send(op uint32, v any) {
	f.t.Helper()
	b, _ := json.Marshal(v)
	if err := writeFrame(f.conn, op, b); err != nil {
		f.t.Fatalf("fake discord write: %v", err)
	}
}

func (f *fakeDiscord) ready(name string) {
	f.t.Helper()
	op, hello := f.read()
	if op != opHandshake || hello["client_id"] != ClientID || hello["v"] != float64(1) {
		f.t.Fatalf("handshake = %d %v", op, hello)
	}
	f.send(opFrame, map[string]any{"cmd": "DISPATCH", "evt": "READY", "unknown": true, "data": map[string]any{"v": 1, "user": map[string]any{"username": "moaibad", "global_name": name}}})
}

func TestConnectReadsUserAndAnswersPing(t *testing.T) {
	f, conn := newFake(t)
	done := make(chan *client)
	go func() {
		c, err := connect(conn, ClientID)
		if err != nil {
			t.Error(err)
		}
		done <- c
	}()
	f.ready("Moa")
	c := <-done
	if c.User != "Moa" {
		t.Fatalf("user = %q", c.User)
	}

	_ = writeFrame(f.conn, opPing, []byte(`{"x":1}`))
	_ = f.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	op, p, err := readFrame(f.conn)
	if err != nil || op != opPong || string(p) != `{"x":1}` {
		t.Fatalf("pong = %d %q %v", op, p, err)
	}

	go func() { _ = c.SetActivity(42, &Activity{Details: "Working on moa"}) }()
	op, msg := f.read()
	args, _ := msg["args"].(map[string]any)
	act, _ := args["activity"].(map[string]any)
	if op != opFrame || msg["cmd"] != "SET_ACTIVITY" || args["pid"] != float64(42) || act["details"] != "Working on moa" {
		t.Fatalf("SET_ACTIVITY = %d %v", op, msg)
	}

	f.send(opFrame, map[string]any{"cmd": "SET_ACTIVITY", "evt": "ERROR", "data": map[string]any{"code": 4000, "message": "child \"activity\" fails"}})
	deadline := time.Now().Add(2 * time.Second)
	for c.Err() == "" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !strings.Contains(c.Err(), "activity") {
		t.Fatalf("Err = %q", c.Err())
	}

	f.conn.Close()
	select {
	case <-c.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("client did not notice Discord going away")
	}
}

func TestClearSendsNullActivity(t *testing.T) {
	f, conn := newFake(t)
	go f.ready("Moa")
	c, err := connect(conn, ClientID)
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = c.SetActivity(1, nil) }()
	_, msg := f.read()
	args := msg["args"].(map[string]any)
	if v, ok := args["activity"]; !ok || v != nil {
		t.Fatalf("activity = %v, want null", args)
	}
}

func TestConnectRefused(t *testing.T) {
	f, conn := newFake(t)
	go func() {
		f.read()
		f.send(opClose, map[string]any{"code": 4000, "message": "Invalid Client ID"})
	}()
	_, err := connect(conn, ClientID)
	if err == nil || !strings.Contains(err.Error(), "Invalid Client ID") {
		t.Fatalf("err = %v", err)
	}
}

func TestConnectFailsOnClosedPipe(t *testing.T) {
	f, conn := newFake(t)
	go func() { f.read(); f.conn.Close() }()
	if _, err := connect(conn, ClientID); err == nil {
		t.Fatal("connect succeeded without READY")
	}
}
