package prompts

import (
	"testing"

	"moa/proto"
)

func TestClaimOnceAndCopyOnWrite(t *testing.T) {
	m := New(nil, nil)
	m.get("s").prompts = []proto.Prompt{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	handedOut := m.update("s").Prompts // what a concurrent broadcast marshals

	if _, ok := m.claim("s", "b"); !ok {
		t.Fatal("first claim failed")
	}
	if _, ok := m.claim("s", "b"); ok {
		t.Fatal("a double click must not claim the prompt twice")
	}
	if len(handedOut) != 3 || handedOut[1].ID != "b" || handedOut[2].ID != "c" {
		t.Fatalf("slice changed under a reader: %+v", handedOut)
	}
	if got := m.update("s").Prompts; len(got) != 2 || got[0].ID != "a" || got[1].ID != "c" {
		t.Fatalf("open prompts: %+v", got)
	}

	m.restore("s", proto.Prompt{ID: "b"})
	m.restore("s", proto.Prompt{ID: "b"})
	if got := m.update("s").Prompts; len(got) != 3 {
		t.Fatalf("after restore: %+v", got)
	}
}
