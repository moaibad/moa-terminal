package discord

import (
	"testing"
	"time"
)

func TestSteadyWaitsForSettle(t *testing.T) {
	s := newSteady(5 * time.Second)
	at := func(sec int) time.Time { return t0.Add(time.Duration(sec) * time.Second) }
	steps := []struct {
		sec  int
		raw  AgentState
		want AgentState
	}{
		{0, StateWorking, StateWorking}, // first sight shows at once
		{2, StateIdle, StateWorking},
		{4, StateWorking, StateWorking}, // a flicker back resets
		{6, StateIdle, StateWorking},
		{10, StateIdle, StateWorking},
		{11, StateIdle, StateIdle}, // idle for 5 s
		{12, StateWaiting, StateIdle},
		{17, StateWaiting, StateWaiting},
	}
	for _, st := range steps {
		if got := s.update("a", st.raw, at(st.sec)); got != st.want {
			t.Fatalf("at %ds raw %v: got %v, want %v", st.sec, st.raw, got, st.want)
		}
	}
	s.keep(map[string]bool{})
	if len(s.byID) != 0 {
		t.Fatal("keep did not forget a closed session")
	}
}
