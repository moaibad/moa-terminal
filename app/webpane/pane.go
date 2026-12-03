// Package webpane is the Browser pane: one native web view per session,
// placed over a spot of moa's window that the UI keeps empty for it
// (WebView2 on Windows, WKWebView on macOS). It is separate from moa's own
// web view: its pages get no Wails bridge and no daemon token, and their
// cookies and storage live in moa's home, not the app's profile.
package webpane

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"
)

//go:embed page.js
var pageScript string

// Bounds is where the pane goes, in the window's CSS pixels as the UI
// measured them, with the UI's devicePixelRatio: each platform turns them
// into its own units (physical pixels for WebView2, points for WKWebView).
type Bounds struct {
	X, Y, Width, Height float64
	Scale               float64
	// The page zoom to show at (0 or 1: none). It rides with the bounds
	// because the two must land together: a view told to zoom and then
	// resized in a separate call laid the page out for the size it had in
	// between, and kept it — the page drew small in the corner of the view.
	Zoom float64
}

// Event is something a page did that the UI shows: "nav" (url, title),
// "console" (level, text), "pick" (an element the user pointed at, with a
// picture of it), "loaded" (url), "error" (url and code of a page that
// failed to load).
type Event struct {
	SessionID string         `json:"sessionId"`
	Kind      string         `json:"kind"`
	Data      map[string]any `json:"data"`
}

// view is one platform web view. Every method runs on the window's UI
// thread (the Manager makes sure of it).
type view interface {
	SetBounds(b Bounds)
	SetVisible(on bool)
	Navigate(url string)
	Eval(js string)
	// SetZoom scales the page the way a browser's zoom does: at half zoom
	// the view's own width counts twice as many CSS pixels, so the page lays
	// out as it would in a window that wide (1: no zoom). SetBounds applies
	// a zoom of its own; this is for the times there is no new place, as
	// after a load (WebView2 drops the zoom factor when the origin changes).
	SetZoom(factor float64)
	// DevTools opens the page's developer tools, and reports whether the
	// platform could: macOS has no public call for it.
	DevTools() bool
	// SetHoles cuts parts out of the view, where moa's own menus and
	// dialogs reach over it: there the page neither draws nor takes the
	// mouse, so moa's page below shows and is clicked. None: the whole view.
	SetHoles(holes []Hole)
	// Screenshot captures what the page shows (its viewport, in device
	// pixels) as a PNG. Cropping is the Manager's, the same everywhere.
	Screenshot(done func(png []byte, err error))
	Close()
}

// Hole is a part of the view, in CSS pixels from its top left corner, with
// the corner radius of what shows through it.
type Hole struct{ X, Y, Width, Height, Radius float64 }

// Rect is a part of the page in CSS pixels.
type Rect struct{ X, Y, Width, Height float64 }

// host is what a platform view needs from the Manager.
type host struct {
	window  uintptr // the native window: HWND, or NSWindow*
	dataDir string  // the pane's own profile folder
	onMsg   func(sessionID, msg string)
	onNav   func(sessionID, url string, ok bool, code string) // code: why a load failed ("" if unknown)
	ui      func(f func())                                    // runs f on the UI thread and waits
}

// Manager keeps the session's views and talks to their pages.
type Manager struct {
	h    host
	emit func(Event)

	mu      sync.Mutex
	views   map[string]view
	pending map[string]chan pageResult
	// The zoom each session's page was last told to use. Kept because a view
	// may not exist yet when the UI asks (and WebView2 drops its zoom factor
	// when a page of another origin loads, so the UI asks again).
	zooms map[string]float64
	seq   int

	// UI thread only.
	wants  map[string]*wanted
	making bool
}

type pageResult struct {
	ok    bool
	value string
}

// New makes a Manager for the native window, keeping profiles in dataDir.
// ui runs a function on the window's UI thread and waits for it; emit
// hands page events to the UI.
func New(window uintptr, dataDir string, ui func(func()), emit func(Event)) *Manager {
	m := &Manager{emit: emit, views: map[string]view{}, pending: map[string]chan pageResult{}, zooms: map[string]float64{}, wants: map[string]*wanted{}}
	m.h = host{window: window, dataDir: dataDir, onMsg: m.message, onNav: m.navigated, ui: ui}
	return m
}

// ErrUnsupported: this platform has no Browser pane.
var ErrUnsupported = errors.New("the Browser pane isn't available on this system")

// Show creates the session's view if needed (loading url) and puts it at b,
// zoomed as b says.
func (m *Manager) Show(sessionID string, b Bounds, url string) error {
	if b.Zoom > 0 {
		m.mu.Lock()
		m.zooms[sessionID] = b.Zoom
		m.mu.Unlock()
	}
	var err error
	m.h.ui(func() {
		err = m.want(sessionID, func(w *wanted) {
			on := true
			w.bounds, w.visible = &b, &on
			if w.url == "" && !w.made {
				w.url = url
			}
		})
	})
	return err
}

// Hide takes the session's view off screen; its page keeps running.
func (m *Manager) Hide(sessionID string) {
	m.h.ui(func() {
		off := false
		_ = m.want(sessionID, func(w *wanted) { w.visible = &off })
	})
}

// HideAll hides every view (a dialog over the window, another tab).
func (m *Manager) HideAll() {
	m.h.ui(func() {
		for _, v := range m.snapshot() {
			v.SetVisible(false)
		}
		off := false
		for _, w := range m.wants {
			w.visible = &off
		}
	})
}

// Navigate loads url in the session's view, creating it hidden if needed
// (an agent may open a page before the user ever showed the pane).
func (m *Manager) Navigate(sessionID, url string) error {
	var err error
	m.h.ui(func() { err = m.want(sessionID, func(w *wanted) { w.url = url }) })
	return err
}

// Has reports whether the session has a view.
func (m *Manager) Has(sessionID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.views[sessionID]
	return ok
}

// Go moves in the page's history ("back", "forward") or reloads it.
func (m *Manager) Go(sessionID, how string) {
	js := map[string]string{"back": "history.back()", "forward": "history.forward()", "reload": "location.reload()"}[how]
	if js != "" {
		m.with(sessionID, func(v view) { v.Eval(js) })
	}
}

// SetZoom zooms the session's page (1: no zoom). A view made afterwards
// opens with it, so an agent's page gets the zoom the user picked too.
func (m *Manager) SetZoom(sessionID string, factor float64) {
	if factor <= 0 {
		factor = 1
	}
	m.mu.Lock()
	m.zooms[sessionID] = factor
	m.mu.Unlock()
	m.with(sessionID, func(v view) { v.SetZoom(factor) })
}

// zoomOf is the session's zoom, 1 when none was asked for.
func (m *Manager) zoomOf(sessionID string) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if z := m.zooms[sessionID]; z > 0 {
		return z
	}
	return 1
}

// CutsHoles reports whether views can have holes (SetHoles). Where they
// can't, the UI hides the view while a menu of moa's is over it.
func CutsHoles() bool { return cutsHoles }

// SetHoles cuts the parts of the session's view that moa's menus cover.
func (m *Manager) SetHoles(sessionID string, holes []Hole) {
	m.with(sessionID, func(v view) { v.SetHoles(holes) })
}

// DevTools opens the page's developer tools in their own window, and
// reports whether they opened — false where the platform has no way to,
// so the toolbar can say what to do instead of doing nothing in silence.
func (m *Manager) DevTools(sessionID string) bool {
	opened := false
	m.with(sessionID, func(v view) { opened = v.DevTools() })
	return opened
}

// Close ends the session's view (its tab closed).
func (m *Manager) Close(sessionID string) {
	m.h.ui(func() {
		if w := m.wants[sessionID]; w != nil {
			w.closed = true // being made: closed once it exists
		}
		m.mu.Lock()
		v := m.views[sessionID]
		delete(m.views, sessionID)
		delete(m.zooms, sessionID)
		m.mu.Unlock()
		if v != nil {
			v.Close()
		}
	})
}

// Run asks the page to do an action of page.js (snapshot, click, fill,
// pickStart, pickStop) and waits for its answer.
func (m *Manager) Run(sessionID, action string, args []string, timeout time.Duration) (string, error) {
	if !m.Has(sessionID) {
		return "", fmt.Errorf("the session has no Browser page open")
	}
	m.mu.Lock()
	m.seq++
	id := strconv.Itoa(m.seq)
	ch := make(chan pageResult, 1)
	m.pending[id] = ch
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.pending, id)
		m.mu.Unlock()
	}()
	a, _ := json.Marshal(args)
	// A page without page.js yet (still loading, or an error page) answers
	// at once instead of letting the caller wait for the timeout.
	js := fmt.Sprintf(`(function(){if(window.__moa){window.__moa.run(%q,%q,%s);return}`+
		`var m=JSON.stringify({t:"result",id:%q,ok:false,value:"no page is loaded: it is still loading, or it failed to load"});`+
		`if(window.chrome&&chrome.webview)chrome.webview.postMessage(m);`+
		`else if(window.webkit&&webkit.messageHandlers&&webkit.messageHandlers.moa)webkit.messageHandlers.moa.postMessage(m)})()`,
		id, action, a, id)
	m.with(sessionID, func(v view) { v.Eval(js) })
	select {
	case r := <-ch:
		if !r.ok {
			return "", errors.New(r.value)
		}
		return r.value, nil
	case <-time.After(timeout):
		return "", fmt.Errorf("the page didn't answer in %s (still loading?)", timeout)
	}
}

// Screenshot returns a PNG of the session's page as it shows.
func (m *Manager) Screenshot(sessionID string, timeout time.Duration) ([]byte, error) {
	if !m.Has(sessionID) {
		return nil, fmt.Errorf("the session has no Browser page open")
	}
	type res struct {
		png []byte
		err error
	}
	ch := make(chan res, 1)
	m.with(sessionID, func(v view) {
		v.Screenshot(func(png []byte, err error) { ch <- res{png, err} })
	})
	select {
	case r := <-ch:
		return r.png, r.err
	case <-time.After(timeout):
		return nil, errors.New("the screenshot took too long")
	}
}

func (m *Manager) with(sessionID string, f func(view)) {
	m.h.ui(func() {
		m.mu.Lock()
		v := m.views[sessionID]
		m.mu.Unlock()
		if v != nil {
			f(v)
		}
	})
}

func (m *Manager) snapshot() []view {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]view, 0, len(m.views))
	for _, v := range m.views {
		out = append(out, v)
	}
	return out
}

// message handles a JSON message a page posted.
func (m *Manager) message(sessionID, msg string) {
	var o map[string]any
	if json.Unmarshal([]byte(msg), &o) != nil {
		return
	}
	switch o["t"] {
	case "result":
		id, _ := o["id"].(string)
		ok, _ := o["ok"].(bool)
		value, _ := o["value"].(string)
		m.mu.Lock()
		ch := m.pending[id]
		m.mu.Unlock()
		if ch != nil {
			select {
			case ch <- pageResult{ok, value}:
			default:
			}
		}
	case "nav", "console", "pick":
		kind := o["t"].(string)
		delete(o, "t")
		if kind == "pick" && o["cancelled"] == nil {
			go m.pickPicture(sessionID, o)
			return
		}
		m.emit(Event{SessionID: sessionID, Kind: kind, Data: o})
	}
}

// pickPicture adds a picture of the picked element (a little room around
// it) before handing the pick to the UI.
func (m *Manager) pickPicture(sessionID string, o map[string]any) {
	if r, ok := o["rect"].(map[string]any); ok {
		f := func(k string) float64 { v, _ := r[k].(float64); return v }
		dpr, _ := o["dpr"].(float64)
		const pad = 8
		clip := Rect{X: f("x") - pad, Y: f("y") - pad, Width: f("width") + 2*pad, Height: f("height") + 2*pad}
		if shot, err := m.Screenshot(sessionID, 5*time.Second); err == nil {
			if png, err := cropPNG(shot, clip, dpr); err == nil {
				o["png"] = png // encoded as base64 by encoding/json
			}
		}
	}
	m.emit(Event{SessionID: sessionID, Kind: "pick", Data: o})
}

// navigated reports a finished navigation; a failed one shows in the UI.
func (m *Manager) navigated(sessionID, url string, ok bool, code string) {
	switch {
	case ok:
		m.emit(Event{SessionID: sessionID, Kind: "loaded", Data: map[string]any{"url": url}})
	case code == "ERR_ABORTED":
		// Cancelled, as by another navigation: not a failure to show.
	default:
		m.emit(Event{SessionID: sessionID, Kind: "error", Data: map[string]any{"url": url, "code": code}})
	}
}
