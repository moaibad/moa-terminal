//go:build darwin

package main

// Zooming (the green button, a double click on the title bar) uses AppKit's
// own animation rather than the one Wails 3.1 puts in its place. Wails'
// zoom: first applies the target frame, puts the start frame back, then
// steps the size on a timer; WKWebView paints in another process and caught
// those jumps, so the window flickered on every zoom, whatever the theme.
// Its other overrides (isZoomed, setFrame:) only differ while that animation
// runs, so with it never started they defer to NSWindow as well.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>

static void useNativeZoom(void) {
	Class wails = NSClassFromString(@"WebviewWindow");
	Method native = class_getInstanceMethod([NSWindow class], @selector(zoom:));
	if (wails == nil || native == NULL) return;
	class_replaceMethod(wails, @selector(zoom:), method_getImplementation(native), method_getTypeEncoding(native));
}
*/
import "C"

func init() { C.useNativeZoom() }
