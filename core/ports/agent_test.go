package ports

import (
	"testing"

	"moa/proto"
)

func TestDropAgentLeavesTheDevServer(t *testing.T) {
	ls := []proto.ListeningPort{
		{Port: 49594, PID: 10, Process: "agy.exe"},   // agy itself
		{Port: 50000, PID: 11, Process: "agy.exe"},   // a helper of agy
		{Port: 5173, PID: 20, Process: "node.exe"},   // the dev server
		{Port: 3000, PID: 21, Process: "python.exe"}, // another one
	}
	got := dropAgent(ls, 10)
	if len(got) != 2 || got[0].Port != 5173 || got[1].Port != 3000 {
		t.Fatalf("agy: %+v", got)
	}
	// A terminal tab: the shell doesn't listen, node under it is the server.
	term := []proto.ListeningPort{{Port: 5173, PID: 20, Process: "node.exe"}}
	if got := dropAgent(term, 1); len(got) != 1 {
		t.Fatalf("terminal: %+v", got)
	}
	// An agent started as `node cli.js` listening itself: only its own
	// socket goes, a node dev server under it stays.
	node := []proto.ListeningPort{{Port: 9000, PID: 1, Process: "node.exe"}, {Port: 5173, PID: 20, Process: "node.exe"}}
	if got := dropAgent(node, 1); len(got) != 1 || got[0].Port != 5173 {
		t.Fatalf("node agent: %+v", got)
	}
}
