//go:build windows

package webpane

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The pane's WebView2 lives in a child window of moa's window, next to the
// one Wails draws the UI in. Child windows paint in z-order and Wails'
// covers the whole window, so a new controller ended up below it: placed
// right, but never seen (found by listing moa's child windows). The pane's
// child window is raised whenever it shows or moves, and hidden with it.

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	procSetWindowPos = user32.NewProc("SetWindowPos")
	procShowWindow   = user32.NewProc("ShowWindow")
)

const (
	swpNoSize        = 0x0001
	swpNoMove        = 0x0002
	swpNoActivate    = 0x0010
	swpNoOwnerZOrder = 0x0200
	swHide           = 0
	swShowNA         = 8
)

// directChildren lists the windows whose parent is top, in z-order.
func directChildren(top uintptr) []windows.HWND {
	var out []windows.HWND
	cb := syscall.NewCallback(func(h windows.HWND, _ uintptr) uintptr {
		if p, _ := getParent(h); p == windows.HWND(top) {
			out = append(out, h)
		}
		return 1
	})
	windows.EnumChildWindows(windows.HWND(top), cb, unsafe.Pointer(nil))
	return out
}

var procGetParent = user32.NewProc("GetParent")

func getParent(h windows.HWND) (windows.HWND, error) {
	r, _, err := procGetParent.Call(uintptr(h))
	if r == 0 {
		return 0, err
	}
	return windows.HWND(r), nil
}

// newChild returns the direct child of top that isn't in before: the
// window a controller just made.
func newChild(top uintptr, before []windows.HWND) windows.HWND {
	seen := map[windows.HWND]bool{}
	for _, h := range before {
		seen[h] = true
	}
	for _, h := range directChildren(top) {
		if !seen[h] {
			return h
		}
	}
	return 0
}

// raise puts h above its siblings (Wails' view), without moving, sizing
// or activating it.
func raise(h windows.HWND) {
	if h != 0 {
		_, _, _ = procSetWindowPos.Call(uintptr(h), 0 /* HWND_TOP */, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpNoOwnerZOrder)
	}
}

func showChild(h windows.HWND, on bool) {
	if h == 0 {
		return
	}
	cmd := uintptr(swHide)
	if on {
		cmd = swShowNA
	}
	_, _, _ = procShowWindow.Call(uintptr(h), cmd)
}
