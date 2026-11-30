package browser

import (
	"strings"
	"testing"
)

// The help an agent reads must cover every action the module accepts;
// a new action that nobody is told about is a feature nobody uses.
func TestToolHelpCoversEveryAction(t *testing.T) {
	help := Tool().Help()
	for _, a := range Actions() {
		if !strings.Contains(help, a) {
			t.Errorf("action %q is missing from the browser tool's help", a)
		}
	}
}

func TestToolNeedsTheWindow(t *testing.T) {
	if !Tool().NeedsWindow {
		t.Error("the pane lives in moa's window, so the tool needs it")
	}
}
