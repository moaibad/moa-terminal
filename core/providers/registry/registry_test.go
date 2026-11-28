package registry

import (
	"testing"

	"moa/core/providers"
)

// claude's chat reads its own transcript file and is the default view;
// agy's and opencode's are rebuilt from lagging sources, so they are beta.
func TestOnlyClaudeHasAStableChat(t *testing.T) {
	want := map[string]bool{"claude": false, "agy": true, "opencode": true}
	for _, p := range All(providers.Deps{}) {
		c := providers.Capabilities(p)
		if p.ID() == "shell" {
			continue // a plain terminal: no chat at all
		}
		if !c.Transcript {
			t.Fatalf("%s: no chat view", p.ID())
		}
		if c.TranscriptBeta != want[p.ID()] {
			t.Fatalf("%s: transcriptBeta = %v", p.ID(), c.TranscriptBeta)
		}
	}
}
