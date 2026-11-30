package agentkit

import "testing"

func TestToolsIsACopy(t *testing.T) {
	k := New(Tool{Name: "browser"})
	got := k.Tools()
	got[0].Name = "changed"
	if k.Tools()[0].Name != "browser" {
		t.Fatal("Tools() handed out the kit's own slice")
	}
}
