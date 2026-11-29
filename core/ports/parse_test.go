package ports

import (
	"reflect"
	"testing"

	"moa/proto"
)

func TestParsePs(t *testing.T) {
	out := []byte("    1     0\n  412     1\ngarbage line\n\n  413   412 \n")
	want := []proc{{1, 0}, {412, 1}, {413, 412}}
	if got := parsePs(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseLsof(t *testing.T) {
	// Shaped like macOS lsof -F pctn output, plus fields we did not ask for.
	out := []byte(`p412
cnode
u501
f23
tIPv4
n127.0.0.1:3000
f24
tIPv6
n[::1]:3000
TST=LISTEN
p500
cPython
f5
tIPv6
n*:8000
f6
tIPv4
n*:8001
f7
tIPv4
nnot-a-socket
f8
tIPv4
n10.0.0.2:5000->10.0.0.3:443
p0
f1
n127.0.0.1:1
`)
	want := []proto.ListeningPort{
		{Port: 3000, PID: 412, Process: "node", Address: "127.0.0.1"},
		{Port: 3000, PID: 412, Process: "node", Address: "::1"},
		{Port: 8000, PID: 500, Process: "Python", Address: "::"},
		{Port: 8001, PID: 500, Process: "Python", Address: "0.0.0.0"},
		{Port: 5000, PID: 500, Process: "Python", Address: "10.0.0.2"},
	}
	if got := parseLsof(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	if got := parseLsof(nil); len(got) != 0 {
		t.Fatalf("empty: %v", got)
	}
}
