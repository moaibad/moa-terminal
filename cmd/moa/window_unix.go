//go:build !windows

package main

import (
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"

	"moa/core/home"
)

func platformApp(_ home.Paths, o application.Options) application.Options {
	// Closing the window ends moa, as it does on Windows; the daemon and
	// every session it owns keep running, which is what the close button
	// promises. Without this macOS would leave an empty app in the Dock.
	o.Mac = application.MacOptions{
		ApplicationShouldTerminateAfterLastWindowClosed: true,
	}
	// WKWebView has no user-data path to redirect and none of WebView2's
	// background services, so there is nothing to switch off here.
	return o
}

func platformWindow(o application.WebviewWindowOptions) application.WebviewWindowOptions {
	if runtime.GOOS != "darwin" {
		o.Frameless = true
		return o
	}
	// Not frameless on macOS: that would take the traffic lights away and
	// leave the window with no native way to close or zoom it. A hidden,
	// transparent title bar keeps them floating over moa's own tab bar,
	// which pads itself out of their way and draws no buttons of its own.
	// The inset-unified style (an empty unified toolbar) moves the lights
	// down to the middle of a 52px strip; plain Hidden pins them near the
	// top edge, off-centre against the UI's bar. TitleBar.svelte matches
	// that 52px on macOS.
	o.Mac = application.MacWindow{
		TitleBar: application.MacTitleBarHiddenInsetUnified,
		// The window is always vibrant, so the Frosted theme can let the
		// desktop show through blurred; every other theme paints an opaque
		// page over it and looks the same as on a plain window. The webview
		// only turns see-through with -tags private_mac_apis (Taskfile);
		// without it the page sits on the webview's own opaque ground and
		// Frosted looks washed out.
		Backdrop: application.MacBackdropTranslucent,
		// moa's UI is dark only: keep the vibrancy material and the native
		// bits (traffic lights, open panels) dark in a light-mode system too.
		Appearance: application.NSAppearanceNameDarkAqua,
		// The tab bar is already marked --wails-draggable, so no invisible
		// drag strip is needed on top of it.
		InvisibleTitleBarHeight: 0,
	}
	return o
}
