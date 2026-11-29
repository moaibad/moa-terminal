// The macOS Browser pane: a WKWebView in moa's NSWindow, above the one
// Wails draws the UI with. cgo compiles this without ARC (no -fobjc-arc),
// like Wails' own Objective-C, so ownership is manual: alloc/init gives +1,
// everything else made here is autoreleased.

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

#include "view_darwin.h"
#include "_cgo_export.h"

// Marks moa's pane views, to tell them from Wails' WKWebView among the
// content view's subviews.
static NSString *const kPaneID = @"moa.webpane";

// The pane is its view's script handler and delegates. Callbacks go to Go
// only while handle is set: Close clears it first, so a late WebKit event
// never reaches a deleted cgo.Handle.
@interface MoaPane : NSObject <WKScriptMessageHandler, WKNavigationDelegate, WKUIDelegate> {
@public
	uintptr_t handle;
	WKWebView *webView; // owned (+1)
}
@end

@implementation MoaPane

- (void)dealloc {
	[webView release];
	[super dealloc];
}

- (void)userContentController:(WKUserContentController *)ucc didReceiveScriptMessage:(WKScriptMessage *)message {
	if (handle == 0 || ![message.body isKindOfClass:[NSString class]]) return;
	const char *s = [(NSString *)message.body UTF8String];
	if (s != NULL) goPaneMessage(handle, (char *)s);
}

- (void)navigated:(NSString *)url ok:(int)ok {
	if (handle == 0) return;
	const char *s = [url isKindOfClass:[NSString class]] ? url.UTF8String : NULL;
	goPaneNavigated(handle, (char *)(s != NULL ? s : ""), ok);
}

- (void)failed:(NSError *)error {
	// A load replaced by a newer one, or a response WebKit hands off instead
	// of showing (a download), is not a page that failed.
	if ([error.domain isEqualToString:NSURLErrorDomain] && error.code == NSURLErrorCancelled) return;
	if ([error.domain isEqualToString:@"WebKitErrorDomain"] && error.code == 102) return;
	NSString *url = error.userInfo[NSURLErrorFailingURLStringErrorKey];
	if (![url isKindOfClass:[NSString class]]) url = webView.URL.absoluteString;
	[self navigated:url ok:0];
}

- (void)webView:(WKWebView *)wv didFinishNavigation:(WKNavigation *)navigation {
	[self navigated:wv.URL.absoluteString ok:1];
}

- (void)webView:(WKWebView *)wv didFailProvisionalNavigation:(WKNavigation *)navigation withError:(NSError *)error {
	[self failed:error];
}

- (void)webView:(WKWebView *)wv didFailNavigation:(WKNavigation *)navigation withError:(NSError *)error {
	[self failed:error];
}

// A crashed page leaves the view blank; showing it as failed lets the user
// reload rather than stare at nothing.
- (void)webViewWebContentProcessDidTerminate:(WKWebView *)wv {
	[self navigated:wv.URL.absoluteString ok:0];
}

// The pane has no windows of its own: a link to a new one (target=_blank,
// window.open) opens in place, as a single-view browser would.
- (WKWebView *)webView:(WKWebView *)wv createWebViewWithConfiguration:(WKWebViewConfiguration *)configuration
	forNavigationAction:(WKNavigationAction *)action windowFeatures:(WKWindowFeatures *)features {
	if (action.targetFrame == nil) [wv loadRequest:action.request];
	return nil;
}

@end

// moaHostWebView finds Wails' own web view, the one moa's page is in.
static WKWebView *moaHostWebView(NSView *content) {
	for (NSView *v in content.subviews) {
		if ([v isKindOfClass:[WKWebView class]] && ![v.identifier isEqualToString:kPaneID]) return (WKWebView *)v;
	}
	return nil;
}

// moaHostZoom is how many points one CSS pixel of moa's page takes: Wails'
// zoom (Window.SetZoom, ZoomIn) sets the host view's pageZoom. moa never
// zooms its page today, so this is 1 in practice.
static CGFloat moaHostZoom(WKWebView *host) {
	if (host == nil) return 1;
	if (@available(macOS 11.0, *)) {
		CGFloat z = host.pageZoom;
		if (z > 0) return z;
	}
	return 1;
}

// moaStore gives the pane its own persistent cookies and storage where macOS
// can (14+); before that, only the default store persists, which it shares
// with moa's own page (a different origin, so pages still can't see moa's).
static WKWebsiteDataStore *moaStore(const char *storeID) {
#if __MAC_OS_X_VERSION_MAX_ALLOWED >= 140000
	if (@available(macOS 14.0, *)) {
		NSString *s = storeID != NULL ? [NSString stringWithUTF8String:storeID] : nil;
		NSUUID *uuid = s != nil ? [[[NSUUID alloc] initWithUUIDString:s] autorelease] : nil;
		if (uuid != nil) return [WKWebsiteDataStore dataStoreForIdentifier:uuid];
	}
#endif
	return [WKWebsiteDataStore defaultDataStore];
}

// moaGiveBackFocus hands the keyboard back to moa's page when the pane
// hides or closes while typing goes to it; a hidden first responder would
// swallow keys meant for moa.
static void moaGiveBackFocus(WKWebView *wv) {
	NSWindow *w = wv.window;
	NSResponder *fr = w.firstResponder;
	if (w != nil && [fr isKindOfClass:[NSView class]] && [(NSView *)fr isDescendantOf:wv]) {
		[w makeFirstResponder:moaHostWebView(wv.superview)];
	}
}

void *moaPaneCreate(uintptr_t nsWindow, uintptr_t handle, const char *script, const char *storeID) {
	@autoreleasepool {
		NSView *content = ((NSWindow *)(void *)nsWindow).contentView;
		NSString *src = script != NULL ? [NSString stringWithUTF8String:script] : nil;
		if (content == nil || src == nil) return NULL;

		MoaPane *pane = [[MoaPane alloc] init]; // +1, given to Go; released in moaPaneClose
		pane->handle = handle;

		WKUserContentController *ucc = [[[WKUserContentController alloc] init] autorelease];
		WKUserScript *us = [[[WKUserScript alloc] initWithSource:src
		                                           injectionTime:WKUserScriptInjectionTimeAtDocumentStart
		                                        forMainFrameOnly:YES] autorelease];
		[ucc addUserScript:us];
		[ucc addScriptMessageHandler:pane name:@"moa"]; // retains pane until Close removes it

		WKWebViewConfiguration *config = [[[WKWebViewConfiguration alloc] init] autorelease];
		config.userContentController = ucc;
		config.websiteDataStore = moaStore(storeID);

		// Start at the page's full size: an agent may load and read a page
		// before the user ever shows the pane, and a 0×0 viewport lays out
		// nothing useful.
		WKWebView *host = moaHostWebView(content);
		WKWebView *wv = [[WKWebView alloc] initWithFrame:(host != nil ? host.frame : content.bounds) configuration:config];
		pane->webView = wv; // the +1 from alloc is the pane's
		wv.identifier = kPaneID;
		// The UI sends new bounds on every layout change; resizing with the
		// window on its own would fight those.
		wv.autoresizingMask = NSViewNotSizable;
		wv.allowsBackForwardNavigationGestures = YES;
		wv.navigationDelegate = pane; // weak in WebKit: the pane outlives the view's use
		wv.UIDelegate = pane;
#if __MAC_OS_X_VERSION_MAX_ALLOWED >= 130300
		// Right click → Inspect Element: the only way into Web Inspector, as
		// there is no public API to open it.
		if (@available(macOS 13.3, *)) wv.inspectable = YES;
#endif
		wv.hidden = YES; // the Manager shows it once it has a place
		[content addSubview:wv positioned:NSWindowAbove relativeTo:nil];
		return pane;
	}
}

void moaPaneSetFrame(void *p, double x, double y, double width, double height) {
	@autoreleasepool {
		WKWebView *wv = ((MoaPane *)p)->webView;
		NSView *content = wv.superview;
		if (content == nil) return;
		WKWebView *host = moaHostWebView(content);
		NSRect page = host != nil ? host.frame : content.bounds;
		CGFloat z = moaHostZoom(host);
		NSRect r = NSMakeRect(NSMinX(page) + x * z, 0, width * z, height * z);
		// CSS counts from the top; a plain NSView (Wails' content view) counts
		// from the bottom.
		r.origin.y = content.isFlipped ? NSMinY(page) + y * z : NSMaxY(page) - (y + height) * z;
		wv.frame = r;
	}
}

void moaPaneSetHidden(void *p, int hidden) {
	@autoreleasepool {
		WKWebView *wv = ((MoaPane *)p)->webView;
		if (hidden) moaGiveBackFocus(wv);
		wv.hidden = hidden ? YES : NO;
	}
}

void moaPaneLoad(void *p, const char *url) {
	@autoreleasepool {
		WKWebView *wv = ((MoaPane *)p)->webView;
		NSString *s = url != NULL ? [NSString stringWithUTF8String:url] : nil;
		NSURL *u = s != nil ? [NSURL URLWithString:s] : nil;
		if (u == nil || u.scheme == nil) return;
		if (u.isFileURL) {
			// loadRequest can't reach a local page's own images and scripts;
			// its folder is what it may read.
			[wv loadFileURL:u allowingReadAccessToURL:[u URLByDeletingLastPathComponent]];
			return;
		}
		[wv loadRequest:[NSURLRequest requestWithURL:u]];
	}
}

void moaPaneEval(void *p, const char *js) {
	@autoreleasepool {
		NSString *s = js != NULL ? [NSString stringWithUTF8String:js] : nil;
		if (s != nil) [((MoaPane *)p)->webView evaluateJavaScript:s completionHandler:nil];
	}
}

// moaPNG draws a snapshot into a bitmap of the view's device pixels. WebKit's
// NSImage is sized in points and may hold a 1x or a 2x picture, while the
// pick cropping in Go counts CSS pixels × devicePixelRatio.
static NSData *moaPNG(NSImage *image, CGFloat scale) {
	NSInteger w = (NSInteger)llround(image.size.width * scale);
	NSInteger h = (NSInteger)llround(image.size.height * scale);
	if (w <= 0 || h <= 0) return nil;
	NSBitmapImageRep *rep = [[[NSBitmapImageRep alloc] initWithBitmapDataPlanes:NULL
	                                                                 pixelsWide:w
	                                                                 pixelsHigh:h
	                                                              bitsPerSample:8
	                                                            samplesPerPixel:4
	                                                                   hasAlpha:YES
	                                                                   isPlanar:NO
	                                                             colorSpaceName:NSDeviceRGBColorSpace
	                                                                bytesPerRow:0
	                                                               bitsPerPixel:0] autorelease];
	NSGraphicsContext *ctx = rep != nil ? [NSGraphicsContext graphicsContextWithBitmapImageRep:rep] : nil;
	if (ctx == nil) return nil;
	[NSGraphicsContext saveGraphicsState];
	[NSGraphicsContext setCurrentContext:ctx];
	[image drawInRect:NSMakeRect(0, 0, w, h) fromRect:NSZeroRect operation:NSCompositingOperationCopy fraction:1.0];
	[NSGraphicsContext restoreGraphicsState];
	return [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
}

void moaPaneSnapshot(void *p, uintptr_t handle) {
	WKWebView *wv = ((MoaPane *)p)->webView;
	CGFloat scale = wv.window != nil ? wv.window.backingScaleFactor : [NSScreen mainScreen].backingScaleFactor;
	if (scale <= 0) scale = 1;
	// The handler runs later on the main thread; it holds only the handle
	// and the scale, never the pane, so a Close in between is harmless.
	[wv takeSnapshotWithConfiguration:nil completionHandler:^(NSImage *image, NSError *error) {
		@autoreleasepool {
			NSData *png = image != nil ? moaPNG(image, scale) : nil;
			if (png == nil) {
				const char *msg = error != nil ? error.localizedDescription.UTF8String : NULL;
				goPaneSnapshot(handle, NULL, 0, (char *)(msg != NULL ? msg : "the page gave no picture"));
				return;
			}
			goPaneSnapshot(handle, (void *)png.bytes, (int)png.length, NULL);
		}
	}];
}

void moaPaneClose(void *p) {
	@autoreleasepool {
		MoaPane *pane = (MoaPane *)p;
		WKWebView *wv = pane->webView;
		pane->handle = 0;
		moaGiveBackFocus(wv);
		[wv stopLoading];
		wv.navigationDelegate = nil;
		wv.UIDelegate = nil;
		// The content controller retains its handler (the pane, which owns
		// the view): without this neither would ever be freed.
		[wv.configuration.userContentController removeScriptMessageHandlerForName:@"moa"];
		[wv removeFromSuperview];
		[pane release]; // releases the view in dealloc; its page ends with it
	}
}
