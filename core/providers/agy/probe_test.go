package agy

import "testing"

// The hold must dominate the chat's own quiet window, or a reload on quiet
// output would still land inside a running turn.
func TestProbeIdleOutlastsTheTranscriptQuietWindow(t *testing.T) {
	p := &Provider{}
	_, _, quiet := p.TranscriptTiming()
	if got := p.ProbeIdleAfter(); got <= quiet {
		t.Fatalf("ProbeIdleAfter = %v, want more than the quiet window %v", got, quiet)
	}
}
