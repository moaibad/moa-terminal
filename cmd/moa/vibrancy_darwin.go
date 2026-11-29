//go:build darwin

package main

// Wails' translucent backdrop is an NSVisualEffectView with the default
// material, which in dark mode is a fairly opaque gray: the Frosted theme
// barely showed the desktop through it. The HUD material is the clear,
// dark glass of macOS' own HUD panels. Every other theme paints an opaque
// page over it, so the material only shows in Frosted.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

static void useClearVibrancy(void *nsWindow) {
	NSWindow *window = (NSWindow *)nsWindow;
	if (window == nil) return;
	for (NSView *v in window.contentView.subviews) {
		if ([v isKindOfClass:[NSVisualEffectView class]]) {
			NSVisualEffectView *e = (NSVisualEffectView *)v;
			e.material = NSVisualEffectMaterialHUDWindow;
			e.blendingMode = NSVisualEffectBlendingModeBehindWindow;
			// Stay clear while the window is in the background too, instead
			// of falling back to the inactive window's flat gray.
			e.state = NSVisualEffectStateActive;
		}
	}
}
*/
import "C"

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func platformAfterCreate(win *application.WebviewWindow) {
	// The effect view exists once the native window does; the runtime-ready
	// event is the first point both are certain. Setting it again on a
	// reload is harmless.
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		application.InvokeSync(func() { C.useClearVibrancy(win.NativeWindow()) })
	})
}
