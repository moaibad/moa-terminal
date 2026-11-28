package agy

import (
	"testing"
	"time"

	"moa/core/acp"
	"moa/proto"
)

func TestNewerConversationFollowsClear(t *testing.T) {
	start := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	at := func(d time.Duration) string { return start.Add(d).Format(time.RFC3339) }
	existed := map[string]bool{"resumed": true, "old": true}
	// Newest first, as freshSessions sorts them.
	ss := []acp.SessionInfo{{SessionID: "resumed", UpdatedAt: at(time.Minute)}, {SessionID: "old", UpdatedAt: at(-time.Hour)}}
	if id, ok := newerConversation(ss, "resumed", start, existed, nil); ok {
		t.Fatalf("moved without a /clear: %q", id)
	}
	ss = append([]acp.SessionInfo{{SessionID: "after_clear", UpdatedAt: at(2 * time.Minute)}}, ss...)
	if id, ok := newerConversation(ss, "resumed", start, existed, nil); !ok || id != "after_clear" {
		t.Fatalf("did not follow /clear: %q %v", id, ok)
	}
	if id, ok := newerConversation(ss, "resumed", start, existed, map[string]bool{"after_clear": true}); ok {
		t.Fatalf("moved to another tab's conversation: %q", id)
	}
	if id, ok := newerConversation(ss, "resumed", start, nil, nil); ok {
		t.Fatalf("moved without knowing what existed at launch: %q", id)
	}
}

func TestScopeIDsTiesIDsToTheConversation(t *testing.T) {
	a := []proto.Message{{ID: "m0"}, {ID: "m1"}}
	b := []proto.Message{{ID: "m0"}}
	scopeIDs(a, "61dd15d7-496e-4bc2")
	scopeIDs(b, "7fbbf91f-927e-4246")
	if a[0].ID == b[0].ID || a[1].ID != "61dd15d7-m1" {
		t.Fatalf("ids: %v %v", a, b)
	}
}
