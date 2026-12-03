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
	zooms   []float64
	closed  bool
}

func (f *fakeView) SetBounds(b Bounds)                  { f.bounds = append(f.bounds, b) }
func (f *fakeView) SetVisible(on bool)                  { f.visible = append(f.visible, on) }
func (f *fakeView) Navigate(url string)                 { f.urls = append(f.urls, url) }
func (f *fakeView) SetZoom(factor float64)              { f.zooms = append(f.zooms, factor) }
func (f *fakeView) Eval(string)                         {}
func (f *fakeView) DevTools() bool                      { return true }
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

func TestZoomReachesAViewMadeLater(t *testing.T) {
	m, made := newTestManager(t, nil)
	// The user picks a zoom before the session ever had a page.
	m.SetZoom("s1", 0.5)
	_ = m.Show("s1", Bounds{Width: 960, Height: 600, Scale: 1, Zoom: 0.5}, "http://x")
	v := made["s1"][0]
	if fmt.Sprint(v.zooms) != "[0.5]" {
		t.Fatalf("zooms %v", v.zooms)
	}
	m.SetZoom("s1", 1)
	if fmt.Sprint(v.zooms) != "[0.5 1]" {
		t.Fatalf("zooms %v", v.zooms)
	}
	// A page of its own gets the session's zoom, not the one before it.
	m.Close("s1")
	_ = m.Show("s1", Bounds{Width: 960, Height: 600, Scale: 1}, "http://x")
	if n := made["s1"][1]; len(n.zooms) != 0 {
		t.Fatalf("a new view was zoomed: %v", n.zooms)
	}
}

func TestBoundsCarryTheZoom(t *testing.T) {
	m, made := newTestManager(t, nil)
	_ = m.Show("s1", Bounds{Width: 1536, Height: 870, Scale: 1, Zoom: 0.8}, "http://x")
	v := made["s1"][0]
	if last := v.bounds[len(v.bounds)-1]; last.Zoom != 0.8 {
		t.Fatalf("the view was placed without its zoom: %+v", last)
	}
	// The zoom a place carried is remembered: a view made for the session
	// later (its page closed and opened again) opens with it.
	m.Close("s1")
	_ = m.Show("s1", Bounds{Width: 1536, Height: 870, Scale: 1}, "http://x")
	if z := made["s1"][1].zooms; len(z) != 0 {
		t.Fatalf("a session's own zoom outlived its page: %v", z)
	}
}
