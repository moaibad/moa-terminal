//go:build darwin

package webpane

// The Objective-C lives in view_darwin.m: a file that //exports Go
// functions may only declare C in its preamble, never define it.

/*
#cgo CFLAGS: -mmacosx-version-min=10.13 -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework WebKit -framework QuartzCore
#include <stdlib.h>
#include "view_darwin.h"
*/
import "C"

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"runtime/cgo"
	"unsafe"
)

// macView is a WKWebView placed in moa's NSWindow, above the one Wails
// draws the UI with. The native object is C's (a retained MoaPane*); C
// reaches this struct back only through self, a cgo.Handle, never a Go
// pointer.
type macView struct {
	pane      unsafe.Pointer // MoaPane*, released by Close
	self      cgo.Handle
	h         *host
	sessionID string
}

func newView(h *host, sessionID, script string) (view, error) {
	if h.window == 0 {
		return nil, errors.New("moa's window isn't ready")
	}
	v := &macView{h: h, sessionID: sessionID}
	v.self = cgo.NewHandle(v)
	cs := C.CString(script)
	defer C.free(unsafe.Pointer(cs))
	cid := C.CString(storeID(h.dataDir))
	defer C.free(unsafe.Pointer(cid))
	// The NSWindow* stays a uintptr until C: turning it into an
	// unsafe.Pointer in Go is what vet warns about.
	v.pane = C.moaPaneCreate(C.uintptr_t(h.window), C.uintptr_t(v.self), cs, cid)
	if v.pane == nil {
		v.self.Delete()
		return nil, errors.New("the Browser pane could not start")
	}
	return v, nil
}

// SetBounds ignores b.Scale: AppKit works in points and maps them to the
// screen's pixels itself; C turns moa's CSS pixels into points.
func (v *macView) SetBounds(b Bounds) {
	z := b.Zoom
	if z <= 0 {
		z = 1
	}
	C.moaPaneSetFrame(v.pane, C.double(b.X), C.double(b.Y), C.double(b.Width), C.double(b.Height), C.double(z))
}

func (v *macView) SetVisible(on bool) {
	hidden := C.int(1)
	if on {
		hidden = 0
	}
	C.moaPaneSetHidden(v.pane, hidden)
}

func (v *macView) Navigate(url string) {
	cs := C.CString(url)
	defer C.free(unsafe.Pointer(cs))
	C.moaPaneLoad(v.pane, cs)
}

func (v *macView) SetZoom(factor float64) {
	C.moaPaneSetZoom(v.pane, C.double(factor))
}

func (v *macView) Eval(js string) {
	cs := C.CString(js)
	defer C.free(unsafe.Pointer(cs))
	C.moaPaneEval(v.pane, cs)
}

const cutsHoles = true

func (v *macView) SetHoles(holes []Hole) {
	// Five numbers a hole, as C reads them.
	flat := make([]C.double, 0, 5*len(holes))
	for _, h := range holes {
		flat = append(flat, C.double(h.X), C.double(h.Y), C.double(h.Width), C.double(h.Height), C.double(h.Radius))
	}
	var p *C.double
	if len(flat) > 0 {
		p = &flat[0]
	}
	C.moaPaneSetHoles(v.pane, p, C.int(len(holes)))
}

// DevTools opens Web Inspector, and says whether it could. WebKit has
// never published a call for it, so view_darwin.m goes through the SPI
// Safari uses; it only works because the view's preferences have
// developer extras on, which is the thing moa was missing and which also
// puts Inspect Element back in the page's own right-click menu.
func (v *macView) DevTools() bool { return bool(C.moaPaneDevTools(v.pane)) }

func (v *macView) Screenshot(done func([]byte, error)) {
	// Its own handle, not the view's: the snapshot may answer after Close.
	C.moaPaneSnapshot(v.pane, C.uintptr_t(cgo.NewHandle(done)))
}

func (v *macView) Close() {
	if v.pane == nil {
		return
	}
	C.moaPaneClose(v.pane) // C stops calling back before it returns
	v.pane = nil
	v.self.Delete()
}

// storeID names the pane's WebKit data store (macOS 14+): a UUID derived
// from the pane's profile folder, so stable, dev and a test MOA_HOME keep
// their cookies apart, as their folders do on Windows.
func storeID(dataDir string) string {
	sum := sha1.Sum([]byte("moa browser pane\x00" + dataDir))
	b := sum[:16]
	b[6] = b[6]&0x0f | 0x50 // version 5 (name-based, SHA-1)
	b[8] = b[8]&0x3f | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// paneOf returns the live view a C callback is for; zero means none (C
// clears its handle when the view closes).
func paneOf(h C.uintptr_t) *macView {
	if h == 0 {
		return nil
	}
	v, _ := cgo.Handle(h).Value().(*macView)
	return v
}

//export goPaneMessage
func goPaneMessage(h C.uintptr_t, msg *C.char) {
	if v := paneOf(h); v != nil {
		v.h.onMsg(v.sessionID, C.GoString(msg))
	}
}

//export goPaneNavigated
func goPaneNavigated(h C.uintptr_t, url *C.char, ok C.int) {
	if v := paneOf(h); v != nil {
		v.h.onNav(v.sessionID, C.GoString(url), ok != 0, "")
	}
}

//export goPaneSnapshot
func goPaneSnapshot(h C.uintptr_t, data unsafe.Pointer, n C.int, errMsg *C.char) {
	handle := cgo.Handle(h)
	done, _ := handle.Value().(func([]byte, error))
	handle.Delete()
	if done == nil {
		return
	}
	if errMsg != nil {
		done(nil, errors.New(C.GoString(errMsg)))
		return
	}
	done(C.GoBytes(data, n), nil)
}
