//go:build windows

package webpane

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"sync"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

// winView is a WebView2 controller placed in moa's window (a child of its
// HWND), next to the one Wails draws the UI with. Its own environment and
// profile folder keep the pages apart from moa's.
type winView struct {
	c       *edge.Chromium
	ui      func(func())
	visible bool
	bounds  edge.Rect    // where it shows (raw pixels), kept while hidden
	hwnd    windows.HWND // its child window in moa's (hwnd_windows.go)
}

func newView(h *host, sessionID, script string) (view, error) {
	if h.window == 0 {
		return nil, errors.New("moa's window isn't ready")
	}
	c := edge.NewChromium()
	c.DataPath = h.dataDir
	c.SetErrorCallback(func(error) {}) // a page's failure is shown by the page, not a dialog
	c.MessageCallback = func(msg string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		h.onMsg(sessionID, msg)
	}
	c.NavigationCompletedCallback = func(sender *edge.ICoreWebView2, args *edge.ICoreWebView2NavigationCompletedEventArgs) {
		url, _ := sender.GetSource()
		ok, code := navigationResult(args)
		h.onNav(sessionID, url, ok, code)
	}
	before := directChildren(h.window)
	if !c.Embed(h.window) {
		return nil, errors.New("WebView2 could not start")
	}
	c.Init(script)
	return &winView{c: c, ui: h.ui, hwnd: newChild(h.window, before)}, nil
}

func (v *winView) SetBounds(b Bounds) {
	s := b.Scale
	if s <= 0 {
		s = 1
	}
	// Raw pixels of the window's client area (go-webview2 puts the
	// controller in COREWEBVIEW2_BOUNDS_MODE_USE_RAW_PIXELS).
	r := edge.Rect{
		Left:   int32(math.Round(b.X * s)),
		Top:    int32(math.Round(b.Y * s)),
		Right:  int32(math.Round((b.X + b.Width) * s)),
		Bottom: int32(math.Round((b.Y + b.Height) * s)),
	}
	v.bounds = r
	// The zoom first: the size is then the last change, and the page lays
	// out for the size it ends up with.
	if b.Zoom > 0 {
		v.SetZoom(b.Zoom)
	}
	v.c.SetSize(r)
	if v.visible {
		raise(v.hwnd)
	}
}

func (v *winView) SetVisible(on bool) {
	v.visible = on
	if on {
		_ = v.c.Show()
		showChild(v.hwnd, true)
		raise(v.hwnd)
	} else {
		_ = v.c.Hide()
		showChild(v.hwnd, false)
	}
}

func (v *winView) Navigate(url string) { v.c.Navigate(url) }
func (v *winView) Eval(js string)      { v.c.Eval(js) }
func (v *winView) DevTools() bool      { v.c.OpenDevToolsWindow(); return true }

// SetZoom is the controller's zoom factor, what Ctrl+scroll does: the page
// relays out for the viewport it gives. WebView2 puts it back to 1 when a
// page of another origin loads, so the UI asks again after each load.
func (v *winView) SetZoom(factor float64) {
	if ctl := v.c.GetController(); ctl != nil {
		_ = ctl.PutZoomFactor(factor)
	}
}

// SetHoles does nothing yet: WebView2 draws in a child window, which would
// need a window region (SetWindowRgn) that nobody has tried on it. The UI
// hides the view under moa's menus instead (cutsHoles).
func (v *winView) SetHoles([]Hole) {}

const cutsHoles = false

func (v *winView) Close() {
	v.c.ShuttingDown()
	// ICoreWebView2Controller::Close ends the page and its browser process;
	// go-webview2 doesn't wrap it.
	if ctl := v.c.GetController(); ctl != nil {
		_, _, _ = comSlot(unsafe.Pointer(ctl), slotControllerClose).Call(uintptr(unsafe.Pointer(ctl)))
	}
}

// Screenshot asks the DevTools protocol for the viewport (Page.captureScreenshot):
// go-webview2 wraps neither it nor CapturePreview, so it is called through
// the interface's vtable.
func (v *winView) Screenshot(done func([]byte, error)) {
	if v.visible {
		v.capture(done)
		return
	}
	// A hidden WebView2 stops drawing, and a capture of it never finishes
	// (an agent's page the user hasn't opened). It shows for the capture,
	// outside the window's client area where nobody sees it, at the size it
	// last had (or a laptop's), then hides again.
	w, h := v.bounds.Right-v.bounds.Left, v.bounds.Bottom-v.bounds.Top
	if w <= 0 || h <= 0 {
		w, h = 1280, 800
	}
	v.c.SetSize(edge.Rect{Left: -30000, Top: -30000, Right: -30000 + w, Bottom: -30000 + h})
	_ = v.c.Show()
	showChild(v.hwnd, true)
	time.AfterFunc(300*time.Millisecond, func() {
		v.ui(func() {
			v.capture(func(png []byte, err error) {
				if !v.visible {
					_ = v.c.Hide()
					showChild(v.hwnd, false)
					v.c.SetSize(v.bounds)
				}
				done(png, err)
			})
		})
	})
}

func (v *winView) capture(done func([]byte, error)) {
	ctl := v.c.GetController()
	if ctl == nil {
		done(nil, errors.New("the page isn't ready"))
		return
	}
	wv, err := ctl.GetCoreWebView2()
	if err != nil || wv == nil {
		done(nil, errors.New("the page isn't ready"))
		return
	}
	callDevTools(wv, "Page.captureScreenshot", `{"format":"png"}`, func(result string, err error) {
		if err != nil {
			done(nil, err)
			return
		}
		var r struct {
			Data string `json:"data"`
		}
		if err := json.Unmarshal([]byte(result), &r); err != nil || r.Data == "" {
			done(nil, errors.New("the page gave no picture"))
			return
		}
		png, err := base64.StdEncoding.DecodeString(r.Data)
		done(png, err)
	})
}

// ---- COM: ICoreWebView2 slots go-webview2 doesn't wrap ----

// Slot numbers in ICoreWebView2's vtable (WebView2.h order; 0-2 are
// IUnknown), and in ICoreWebView2NavigationCompletedEventArgs'.
const (
	slotCallDevToolsProtocolMethod = 36
	slotNavGetIsSuccess            = 3
	slotNavGetWebErrorStatus       = 4
	slotControllerClose            = 24 // ICoreWebView2Controller
)

// comSlot returns the method in slot n of a COM object's vtable: its first
// word points to the vtable, an array of function pointers.
func comSlot(obj unsafe.Pointer, n int) edge.ComProc {
	vtbl := *(*unsafe.Pointer)(obj)
	return *(*edge.ComProc)(unsafe.Add(vtbl, n*int(unsafe.Sizeof(uintptr(0)))))
}

// navigationResult reads ICoreWebView2NavigationCompletedEventArgs: whether
// the load worked and, if not, why, named as Chromium's own error page
// names it. Unknown counts as success: no error is shown.
func navigationResult(args *edge.ICoreWebView2NavigationCompletedEventArgs) (bool, string) {
	if args == nil {
		return true, ""
	}
	var ok int32
	hr, _, _ := comSlot(unsafe.Pointer(args), slotNavGetIsSuccess).Call(uintptr(unsafe.Pointer(args)), uintptr(unsafe.Pointer(&ok)))
	if int32(hr) < 0 || ok != 0 {
		return true, ""
	}
	var status int32
	_, _, _ = comSlot(unsafe.Pointer(args), slotNavGetWebErrorStatus).Call(uintptr(unsafe.Pointer(args)), uintptr(unsafe.Pointer(&status)))
	return false, webErrorName(status)
}

// webErrorName names a COREWEBVIEW2_WEB_ERROR_STATUS.
func webErrorName(status int32) string {
	names := map[int32]string{
		1: "ERR_CERT_COMMON_NAME_INVALID", 2: "ERR_CERT_DATE_INVALID", 3: "ERR_BAD_SSL_CLIENT_AUTH_CERT",
		4: "ERR_CERT_REVOKED", 5: "ERR_CERT_INVALID", 6: "ERR_ADDRESS_UNREACHABLE", 7: "ERR_TIMED_OUT",
		8: "ERR_INVALID_RESPONSE", 9: "ERR_CONNECTION_ABORTED", 10: "ERR_CONNECTION_RESET",
		11: "ERR_INTERNET_DISCONNECTED", 12: "ERR_CONNECTION_REFUSED", 13: "ERR_NAME_NOT_RESOLVED",
		14: "ERR_ABORTED", 15: "ERR_TOO_MANY_REDIRECTS", 16: "ERR_UNEXPECTED",
		17: "ERR_INVALID_AUTH_CREDENTIALS", 18: "ERR_PROXY_AUTH_REQUESTED",
	}
	if n, ok := names[status]; ok {
		return n
	}
	return "ERR_FAILED"
}

// devtoolsDone is a COM ICoreWebView2CallDevToolsProtocolMethodCompletedHandler.
type devtoolsDone struct {
	vtbl *devtoolsDoneVtbl
	done func(string, error)
}

type devtoolsDoneVtbl struct {
	QueryInterface, AddRef, Release, Invoke edge.ComProc
}

// Handlers handed to WebView2 stay referenced here until it calls them:
// the native side holds a raw pointer the garbage collector can't see.
var (
	devtoolsMu      sync.Mutex
	devtoolsPending = map[*devtoolsDone]struct{}{}
)

var devtoolsVtbl = &devtoolsDoneVtbl{
	QueryInterface: edge.NewComProc(func(this *devtoolsDone, refiid, object uintptr) uintptr { return 0 }),
	AddRef:         edge.NewComProc(func(this *devtoolsDone) uintptr { return 1 }),
	Release:        edge.NewComProc(func(this *devtoolsDone) uintptr { return 1 }),
	Invoke: edge.NewComProc(func(this *devtoolsDone, errorCode uintptr, json *uint16) uintptr {
		devtoolsMu.Lock()
		delete(devtoolsPending, this)
		devtoolsMu.Unlock()
		if int32(errorCode) < 0 {
			this.done("", windows.Errno(errorCode))
		} else {
			this.done(windows.UTF16PtrToString(json), nil)
		}
		return 0
	}),
}

func callDevTools(wv *edge.ICoreWebView2, method, params string, done func(string, error)) {
	h := &devtoolsDone{vtbl: devtoolsVtbl, done: done}
	devtoolsMu.Lock()
	devtoolsPending[h] = struct{}{}
	devtoolsMu.Unlock()
	m, _ := windows.UTF16PtrFromString(method)
	p, _ := windows.UTF16PtrFromString(params)
	hr, _, _ := comSlot(unsafe.Pointer(wv), slotCallDevToolsProtocolMethod).Call(
		uintptr(unsafe.Pointer(wv)), uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(h)))
	if int32(hr) < 0 {
		devtoolsMu.Lock()
		delete(devtoolsPending, h)
		devtoolsMu.Unlock()
		done("", windows.Errno(hr))
	}
}
