package app

import (
	"encoding/base64"
	"errors"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"moa/app/webpane"
)

// The Browser pane's native web views, driven by the UI. The UI keeps a
// spot of the window empty and tells where it is; the views are created on
// first use, one per session, and outlive switching tabs.

// BrowserEvent is the Wails event carrying what pages report (address,
// console errors, a picked element).
const BrowserEvent = "browser:event"

type browserState struct {
	once sync.Once
	win  *application.WebviewWindow
	m    *webpane.Manager
	err  error
}

// AttachWindow gives the service moa's window, which the Browser pane's
// views live in. Called once, right after the window is made.
func (s *Service) AttachWindow(win *application.WebviewWindow) {
	s.browser.win = win
}

// panes returns the Manager, made on first use: the window's native handle
// only exists once the window is shown.
func (s *Service) panes() (*webpane.Manager, error) {
	b := &s.browser
	b.once.Do(func() {
		if b.win == nil {
			b.err = errors.New("moa's window isn't ready")
			return
		}
		handle := uintptr(b.win.NativeWindow())
		if handle == 0 {
			b.err = errors.New("moa's window isn't ready")
			return
		}
		b.m = webpane.New(handle, filepath.Join(s.paths.Root, "browser"),
			func(f func()) { application.InvokeSync(f) },
			func(ev webpane.Event) { application.Get().Event.Emit(BrowserEvent, ev) })
	})
	return b.m, b.err
}

// BrowserShow puts the session's page at a spot of the window (CSS pixels,
// with the UI's devicePixelRatio), zoomed as zoom says (1: no zoom), and
// loads url when the view is new.
func (s *Service) BrowserShow(sessionID string, x, y, width, height, scale float64, url string, zoom float64) error {
	m, err := s.panes()
	if err != nil {
		return err
	}
	return m.Show(sessionID, webpane.Bounds{X: x, Y: y, Width: width, Height: height, Scale: scale, Zoom: zoom}, url)
}

// BrowserHide takes the session's page off screen; it keeps running.
func (s *Service) BrowserHide(sessionID string) {
	if m, err := s.panes(); err == nil {
		m.Hide(sessionID)
	}
}

// BrowserHideAll hides every page: a dialog or menu of moa's is over the
// pane, and a native view would cover it.
func (s *Service) BrowserHideAll() {
	if m, err := s.panes(); err == nil {
		m.HideAll()
	}
}

// BrowserCutsHoles reports whether pages can let moa's menus show through
// them (BrowserHoles); where not, the UI hides a page under a menu.
func (s *Service) BrowserCutsHoles() bool { return webpane.CutsHoles() }

// BrowserHoles cuts the parts of the session's page that moa's menus and
// dialogs reach over (CSS pixels from the page's top left; none: whole).
func (s *Service) BrowserHoles(sessionID string, holes []webpane.Hole) {
	if m, err := s.panes(); err == nil {
		m.SetHoles(sessionID, holes)
	}
}

// BrowserNavigate loads url in the session's page (made hidden if new).
func (s *Service) BrowserNavigate(sessionID, url string) error {
	m, err := s.panes()
	if err != nil {
		return err
	}
	return m.Navigate(sessionID, url)
}

// BrowserZoom zooms the session's page (1: no zoom), the way a browser's
// zoom does: the page lays out for the wider viewport a smaller factor
// gives. The UI asks again after each load, since WebView2 drops it.
func (s *Service) BrowserZoom(sessionID string, factor float64) {
	if m, err := s.panes(); err == nil {
		m.SetZoom(sessionID, factor)
	}
}

// BrowserGo is back, forward or reload.
func (s *Service) BrowserGo(sessionID, how string) {
	if m, err := s.panes(); err == nil {
		m.Go(sessionID, how)
	}
}

// BrowserDevTools opens the page's developer tools, and reports whether
// they opened: on macOS there is no public call for it, and a button that
// does nothing in silence is worse than one that says so.
func (s *Service) BrowserDevTools(sessionID string) bool {
	if m, err := s.panes(); err == nil {
		return m.DevTools(sessionID)
	}
	return false
}

// BrowserClose ends the session's page (its tab closed).
func (s *Service) BrowserClose(sessionID string) {
	if m, err := s.panes(); err == nil {
		m.Close(sessionID)
	}
}

// BrowserHas reports whether the session has a page.
func (s *Service) BrowserHas(sessionID string) bool {
	m, err := s.panes()
	return err == nil && m.Has(sessionID)
}

// BrowserRun does an action of the page script: snapshot, click, fill,
// pickStart, pickStop.
func (s *Service) BrowserRun(sessionID, action string, args []string) (string, error) {
	m, err := s.panes()
	if err != nil {
		return "", err
	}
	return m.Run(sessionID, action, args, 15*time.Second)
}

// BrowserScreenshot returns a PNG of the session's page, base64.
func (s *Service) BrowserScreenshot(sessionID string) (string, error) {
	m, err := s.panes()
	if err != nil {
		return "", err
	}
	png, err := m.Screenshot(sessionID, 10*time.Second)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(png), nil
}
