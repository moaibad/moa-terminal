package ports

import (
	"reflect"
	"testing"

	"moa/proto"
)

func TestDescendants(t *testing.T) {
	procs := []proc{
		{pid: 0, ppid: 0}, {pid: 1, ppid: 0},
		{pid: 10, ppid: 1}, // root
		{pid: 11, ppid: 10}, {pid: 12, ppid: 11}, {pid: 13, ppid: 12},
		{pid: 20, ppid: 1}, {pid: 21, ppid: 20}, // unrelated
	}
	got := descendants(10, procs)
	want := map[int]bool{10: true, 11: true, 12: true, 13: true}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := descendants(99, procs); !reflect.DeepEqual(got, map[int]bool{99: true}) {
		t.Fatalf("unknown root: %v", got)
	}
}

func TestMerge(t *testing.T) {
	ls := []proto.ListeningPort{
		{Port: 5173, PID: 12, Process: "node", Address: "::1"},
		{Port: 3000, PID: 12, Process: "node", Address: "::"},
		{Port: 3000, PID: 12, Process: "node", Address: "0.0.0.0"},
		{Port: 8080, PID: 13, Process: "python3", Address: "192.168.1.5"},
		{Port: 8080, PID: 13, Process: "python3", Address: "127.0.0.1"},
		{Port: 4000, PID: 99, Process: "other", Address: "127.0.0.1"}, // not the session's
		{Port: 0, PID: 12, Address: "127.0.0.1"},
	}
	got := merge(ls, map[int]bool{12: true, 13: true})
	want := []proto.ListeningPort{
		{Port: 3000, PID: 12, Process: "node", Address: "0.0.0.0"},
		{Port: 5173, PID: 12, Process: "node", Address: "::1"},
		{Port: 8080, PID: 13, Process: "python3", Address: "127.0.0.1"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	if got := merge(nil, map[int]bool{1: true}); got == nil || len(got) != 0 {
		t.Fatalf("empty: %#v (must encode as [], not null)", got)
	}
}
