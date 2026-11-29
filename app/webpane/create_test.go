package webpane

import (
	"fmt"
	"testing"
)

type fakeView struct {
	id      string
	bounds  []Bounds
	visible []bool
	urls    []string
	closed  bool
}

func (f *fakeView) SetBounds(b Bounds)                  { f.bounds = append(f.bounds, b) }
func (f *fakeView) SetVisible(on bool)                  { f.visible = append(f.visible, on) }
func (f *fakeView) Navigate(url string)                 { f.urls = append(f.urls, url) }
func (f *fakeView) Eval(string)                         {}
func (f *fakeView) DevTools()                           {}
func (f *fakeView) SetHoles([]Hole)                     {}
func (f *fakeView) Screenshot(done func([]byte, error)) { done(nil, nil) }
func (f *fakeView) Close()                              { f.closed = true }

func (f *fakeView) shown() bool { return len(f.visible) > 0 && f.visible[len(f.visible)-1] }

// newTestManager runs "UI" calls inline, as the real one does on the UI
// thread, and lets a test act while a view is being made (WebView2 pumps
// messages then, so the UI's next calls arrive inside the creation).
func newTestManager(t *testing.T, during func(m *Manager, id string)) (*Manager, map[string][]*fakeView) {
	made := map[string][]*fakeView{}
	m := New(1, t.TempDir(), func(f func()) { f() }, func(Event) {})
	old := makeView
	makeView = func(h *host, id, script string) (view, error) {
		v := &fakeView{id: id}
		made[id] = append(made[id], v)
		if during != nil {
			during(m, id)
		}
		return v, nil
	}
	t.Cleanup(func() { makeView = old })
	return m, made
}

func TestCallsDuringCreationMakeNoSecondView(t *testing.T) {
	calls := 0
	m, made := newTestManager(t, func(m *Manager, id string) {
		calls++
		if calls == 1 {
			// The ResizeObserver's next Show, and a hide, arrive mid-creation.
			_ = m.Show(id, Bounds{X: 600, Width: 680, Height: 600, Scale: 1}, "http://x")
		}
	})
	if err := m.Show("s1", Bounds{X: 800, Width: 470, Height: 600, Scale: 1}, "http://x"); err != nil {
		t.Fatal(err)
	}
	if n := len(made["s1"]); n != 1 {
		t.Fatalf("%d views made for one session", n)
	}
	v := made["s1"][0]
	if last := v.bounds[len(v.bounds)-1]; last.X != 600 || last.Width != 680 {
		t.Fatalf("stale bounds applied last: %+v", last)
	}
	if !v.shown() || len(v.urls) != 1 {
		t.Fatalf("visible %v urls %v", v.visible, v.urls)
	}
}

func TestAgentPageStaysHiddenAndNavigateKeepsVisibility(t *testing.T) {
	m, made := newTestManager(t, nil)
	_ = m.Navigate("s1", "http://a")
	v := made["s1"][0]
	if v.shown() {
		t.Fatal("a page an agent opened must stay hidden")
	}
	_ = m.Show("s1", Bounds{Width: 100, Height: 100}, "")
	_ = m.Navigate("s1", "http://b")
	if !v.shown() || fmt.Sprint(v.urls) != "[http://a http://b]" {
		t.Fatalf("visible %v urls %v", v.visible, v.urls)
	}
	m.Hide("s1")
	if v.shown() {
		t.Fatal("hide didn't hide")
	}
}

func TestCloseDuringCreation(t *testing.T) {
	m, made := newTestManager(t, func(m *Manager, id string) { m.Close(id) })
	_ = m.Show("s1", Bounds{Width: 10, Height: 10}, "")
	if !made["s1"][0].closed || m.Has("s1") {
		t.Fatal("a view closed while being made must end up closed")
	}
}
