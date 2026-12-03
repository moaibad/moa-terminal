// The macOS Browser pane: a WKWebView in moa's NSWindow, above the one
// Wails draws the UI with. cgo compiles this without ARC (no -fobjc-arc),
// like Wails' own Objective-C, so ownership is manual: alloc/init gives +1,
// everything else made here is autoreleased.

#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>
#import <WebKit/WebKit.h>
#import <objc/message.h>
#import <objc/runtime.h>

#include "view_darwin.h"
#include "_cgo_export.h"

// Marks moa's pane views, to tell them from Wails' WKWebView among the
// content view's subviews.
static NSString *const kPaneID = @"moa.webpane";

// MoaWebView is the pane's WKWebView with holes cut out of it where moa's
// menus and dialogs reach over the pane: a native view draws above all of
// moa's page, so without them a menu would open under the page. A mask
// takes the page's pixels out of a hole and hitTest hands its clicks on to
// moa's page below; the page itself keeps running and stays on screen,
// where hiding it while a menu was open made it blink.
@interface MoaWebView : WKWebView {
@public
	NSArray *holes;   // NSValue rects, in the view's own (flipped) points; owned
	NSArray *radii;   // NSNumber corner radius per hole, in points; owned
}
@end

@implementation MoaWebView

- (void)dealloc {
	[holes release];
	[radii release];
	[super dealloc];
}

// inHole: p is in the view's own coordinates.
- (BOOL)inHole:(NSPoint)p {
	for (NSValue *h in holes) {
		if (NSPointInRect(p, h.rectValue)) return YES;
	}
	return NO;
}

- (NSView *)hitTest:(NSPoint)point {
	if (holes.count > 0 && [self inHole:[self convertPoint:point fromView:self.superview]]) return nil;
	return [super hitTest:point];
}

@end

// ---- one web view under the mouse ----
//
// Mouse moves don't go through hitTest: WebKit's tracking area (owned by a
// WKMouseTrackingObserver, not the view) hands every move inside a web view
// to it, whatever covers it. With the pane over moa's page both got each
// move, both set hover and both asked for their own cursor, so the cursor
// flipped between the page's (a link's pointer) and moa's (an arrow). These
// keep each move for the one view the mouse is really over: the pane,
// except in its holes, where moa's page is. A view that stops getting moves
// is told the mouse left, so its hover doesn't stay stuck.

static IMP moaOrigMoved, moaOrigEntered, moaOrigExited;
static char kObservedView, kMouseAway;

// moaObservedView finds the web view a tracking observer works for: moa's
// page or a pane, both direct subviews of the window's content view.
static NSView *moaObservedView(id observer, NSWindow *window) {
	NSView *cached = objc_getAssociatedObject(observer, &kObservedView);
	if (cached != nil) return cached;
	for (NSView *v in window.contentView.subviews) {
		if (![v isKindOfClass:[WKWebView class]]) continue;
		for (NSTrackingArea *a in v.trackingAreas) {
			if (a.owner == observer) {
				// Assign, not retain: the view owns its observer, and both go together.
				objc_setAssociatedObject(observer, &kObservedView, v, OBJC_ASSOCIATION_ASSIGN);
				return v;
			}
		}
	}
	return nil;
}

// moaMouseElsewhere: the mouse is over some other web view than view.
static BOOL moaMouseElsewhere(NSView *view, NSEvent *e) {
	if (view == nil || view.window == nil) return NO;
	if ([view isKindOfClass:[MoaWebView class]]) {
		return [(MoaWebView *)view inHole:[view convertPoint:e.locationInWindow fromView:nil]];
	}
	NSView *content = view.window.contentView;
	NSPoint p = [content convertPoint:e.locationInWindow fromView:nil];
	for (NSView *v in content.subviews) {
		if (v == view || v.hidden || ![v isKindOfClass:[MoaWebView class]] || !NSPointInRect(p, v.frame)) continue;
		if (![(MoaWebView *)v inHole:[v convertPoint:e.locationInWindow fromView:nil]]) return YES;
	}
	return NO;
}

static NSEvent *moaEnterExit(NSEventType type, NSEvent *e) {
	return [NSEvent enterExitEventWithType:type location:e.locationInWindow modifierFlags:e.modifierFlags
	                             timestamp:e.timestamp windowNumber:e.windowNumber context:nil
	                           eventNumber:0 trackingNumber:0 userData:NULL];
}

static void moaMouseMoved(id self, SEL _cmd, NSEvent *e) {
	NSView *view = moaObservedView(self, e.window);
	BOOL away = [objc_getAssociatedObject(self, &kMouseAway) boolValue];
	if (moaMouseElsewhere(view, e)) {
		if (!away) {
			objc_setAssociatedObject(self, &kMouseAway, @YES, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
			((void (*)(id, SEL, NSEvent *))moaOrigExited)(self, @selector(mouseExited:), moaEnterExit(NSEventTypeMouseExited, e));
		}
		return;
	}
	if (away) {
		objc_setAssociatedObject(self, &kMouseAway, @NO, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
		((void (*)(id, SEL, NSEvent *))moaOrigEntered)(self, @selector(mouseEntered:), moaEnterExit(NSEventTypeMouseEntered, e));
	}
	((void (*)(id, SEL, NSEvent *))moaOrigMoved)(self, _cmd, e);
}

// An entry straight into a part another view owns counts as already away.
static void moaMouseEntered(id self, SEL _cmd, NSEvent *e) {
	if (moaMouseElsewhere(moaObservedView(self, e.window), e)) {
		objc_setAssociatedObject(self, &kMouseAway, @YES, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
		return;
	}
	objc_setAssociatedObject(self, &kMouseAway, @NO, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
	((void (*)(id, SEL, NSEvent *))moaOrigEntered)(self, _cmd, e);
}

// moaRouteMouse installs the above once. WKMouseTrackingObserver is
// WebKit's own; if a macOS without it (or with other methods) comes, moves
// simply go on reaching both views, as before.
static void moaRouteMouse(void) {
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		Class c = NSClassFromString(@"WKMouseTrackingObserver");
		Method moved = c ? class_getInstanceMethod(c, @selector(mouseMoved:)) : NULL;
		Method entered = c ? class_getInstanceMethod(c, @selector(mouseEntered:)) : NULL;
		Method exited = c ? class_getInstanceMethod(c, @selector(mouseExited:)) : NULL;
		if (moved == NULL || entered == NULL || exited == NULL) return;
		moaOrigExited = method_getImplementation(exited);
		moaOrigEntered = method_setImplementation(entered, (IMP)moaMouseEntered);
		moaOrigMoved = method_setImplementation(moved, (IMP)moaMouseMoved);
	});
}

static CGPathRef moaHolePath(NSRect r, CGFloat radius) {
	CGFloat rad = MAX(0, MIN(radius, MIN(r.size.width, r.size.height) / 2));
	return rad > 0 ? CGPathCreateWithRoundedRect(NSRectToCGRect(r), rad, rad, NULL) : CGPathCreateWithRect(NSRectToCGRect(r), NULL);
}

// moaApplyMask rebuilds the mask from the holes and the view's current
// size; called when either changes. A flipped layer (WKWebView's) counts a
// mask's y from the top, like CSS.
static void moaApplyMask(MoaWebView *wv) {
	[CATransaction begin];
	[CATransaction setDisableActions:YES]; // no fade: the mask must follow the menu at once
	if (wv->holes.count == 0) {
		wv.layer.mask = nil;
		[CATransaction commit];
		return;
	}
	wv.wantsLayer = YES;
	CGRect b = wv.layer.bounds;
	NSMutableArray *paths = [NSMutableArray array];
	for (NSUInteger i = 0; i < wv->holes.count; i++) {
		NSRect r = [wv->holes[i] rectValue];
		if (!wv.layer.geometryFlipped) r.origin.y = b.size.height - NSMaxY(r);
		CGPathRef p = moaHolePath(r, [wv->radii[i] doubleValue]);
		[paths addObject:(id)p];
		CGPathRelease(p);
	}
	CGPathRef mask = NULL;
#if __MAC_OS_X_VERSION_MAX_ALLOWED >= 140000
	if (@available(macOS 14.0, *)) {
		// Subtracted one by one, so holes that overlap (a submenu beside
		// its menu) stay open where they meet.
		mask = CGPathCreateWithRect(b, NULL);
		for (id p in paths) {
			CGPathRef next = CGPathCreateCopyBySubtractingPath(mask, (CGPathRef)p, false);
			CGPathRelease(mask);
			mask = next;
		}
	}
#endif
	CAShapeLayer *shape = [CAShapeLayer layer];
	shape.frame = b;
	if (mask != NULL) {
		shape.path = mask;
		CGPathRelease(mask);
	} else {
		// Before macOS 14 there is no path subtraction: even-odd filling
		// cuts the holes, but reopens any place where two of them overlap.
		CGMutablePathRef p = CGPathCreateMutable();
		CGPathAddRect(p, NULL, b);
		for (id h in paths) CGPathAddPath(p, NULL, (CGPathRef)h);
		shape.path = p;
		shape.fillRule = kCAFillRuleEvenOdd;
		CGPathRelease(p);
	}
	wv.layer.mask = shape;
	[CATransaction commit];
}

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
		// Developer extras, which is what actually turns Web Inspector on:
		// `inspectable` below only lets Safari attach from outside, and
		// without this the context menu has no Inspect Element and the
		// inspector refuses to connect at all (probed 2026-12-04: with it,
		// `_WKInspector` reports connected the moment it is shown; without
		// it, nothing happens). WebKit has never published either one, so
		// the selector is asked for before it is used.
		SEL extras = NSSelectorFromString(@"_setDeveloperExtrasEnabled:");
		if ([config.preferences respondsToSelector:extras]) {
			((void (*)(id, SEL, BOOL))objc_msgSend)(config.preferences, extras, YES);
		}

		// Start at the page's full size: an agent may load and read a page
		// before the user ever shows the pane, and a 0×0 viewport lays out
		// nothing useful.
		WKWebView *host = moaHostWebView(content);
		moaRouteMouse();
		WKWebView *wv = [[MoaWebView alloc] initWithFrame:(host != nil ? host.frame : content.bounds) configuration:config];
		pane->webView = wv; // the +1 from alloc is the pane's
		wv.identifier = kPaneID;
		// The UI sends new bounds on every layout change; resizing with the
		// window on its own would fight those.
		wv.autoresizingMask = NSViewNotSizable;
		wv.allowsBackForwardNavigationGestures = YES;
		wv.navigationDelegate = pane; // weak in WebKit: the pane outlives the view's use
		wv.UIDelegate = pane;
#if __MAC_OS_X_VERSION_MAX_ALLOWED >= 130300
		// Lets Safari's Develop menu attach to this view from outside.
		// It is not what puts Inspect Element in the page's own menu:
		// developer extras, above, is.
		if (@available(macOS 13.3, *)) wv.inspectable = YES;
#endif
		wv.hidden = YES; // the Manager shows it once it has a place
		[content addSubview:wv positioned:NSWindowAbove relativeTo:nil];
		return pane;
	}
}

void moaPaneSetFrame(void *p, double x, double y, double width, double height, double zoom) {
	@autoreleasepool {
		WKWebView *wv = ((MoaPane *)p)->webView;
		moaPaneSetZoom(p, zoom);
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
		moaApplyMask((MoaWebView *)wv);
	}
}

void moaPaneSetHoles(void *p, const double *v, int n) {
	@autoreleasepool {
		MoaWebView *wv = (MoaWebView *)((MoaPane *)p)->webView;
		CGFloat z = moaHostZoom(moaHostWebView(wv.superview));
		NSMutableArray *holes = [NSMutableArray array];
		NSMutableArray *radii = [NSMutableArray array];
		for (int i = 0; i < n; i++) {
			const double *h = v + 5 * i;
			// Whole, not cut to the view: a menu that starts in moa's toolbar
			// above the pane has its rounded corners up there, and rounding
			// the part inside the view let the page show at the view's edge.
			NSRect r = NSMakeRect(h[0] * z, h[1] * z, h[2] * z, h[3] * z);
			if (!NSIntersectsRect(r, wv.bounds)) continue;
			[holes addObject:[NSValue valueWithRect:r]];
			[radii addObject:@(h[4] * z)];
		}
		[wv->holes release];
		[wv->radii release];
		wv->holes = [holes copy];
		wv->radii = [radii copy];
		moaApplyMask(wv);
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

// moaDetachInspector puts Web Inspector in a window of its own, as it is
// on Windows, and puts the pane back where moa had it.
//
// Attaching does two things to the view it inspects: it makes room by
// resizing it, and — because the pane is a subview moa places by hand
// rather than one its superview lays out — it widens it to the whole
// window and leaves it there. Detaching alone does not undo that: probed
// 2026-12-04, a pane of 700x605 at (500,0) came back 1200x605 at (0,0),
// which is how a docked inspector ended up covering moa's sidebar.
//
// Detaching is also asked several times, because it only takes once
// WebKit has finished attaching, a few turns of the run loop after show:
// asked straight after, it is silently ignored and the inspector stays
// docked (at 0 s it stays, at 0.3 s it comes out). An inspector already
// out ignores the rest, and the frame is restored after each try. The UI
// sends the pane's place again on its next layout anyway; this is so it
// does not look wrong until then. The block retains the view, so a pane
// closed meanwhile is a late no-op and not a crash.
static void moaDetachInspector(WKWebView *wv) {
	static const double again[] = {0.0, 0.1, 0.3, 0.7, 1.5};
	NSRect placed = wv.frame;
	for (size_t i = 0; i < sizeof(again) / sizeof(again[0]); i++) {
		dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(again[i] * NSEC_PER_SEC)),
		               dispatch_get_main_queue(), ^{
			SEL inspector = NSSelectorFromString(@"_inspector");
			SEL detach = NSSelectorFromString(@"detach");
			if (![wv respondsToSelector:inspector]) return;
			id insp = ((id (*)(id, SEL))objc_msgSend)(wv, inspector);
			if (insp != nil && [insp respondsToSelector:detach]) {
				((void (*)(id, SEL))objc_msgSend)(insp, detach);
			}
			if (!NSEqualRects(wv.frame, placed)) {
				wv.frame = placed;
				moaApplyMask((MoaWebView *)wv);
			}
		});
	}
}

// moaPaneDevTools opens Web Inspector on the page and reports whether it
// connected. WebKit has never published a call for it, so this is the SPI
// Safari itself uses; both hops are asked for before they are taken, and
// `isConnected` answers at once, so a macOS where this stops working says
// so instead of leaving a button that does nothing.
bool moaPaneDevTools(void *p) {
	@autoreleasepool {
		WKWebView *wv = ((MoaPane *)p)->webView;
		SEL inspector = NSSelectorFromString(@"_inspector");
		if (wv == nil || ![wv respondsToSelector:inspector]) return false;
		id insp = ((id (*)(id, SEL))objc_msgSend)(wv, inspector);
		SEL show = NSSelectorFromString(@"show");
		SEL connected = NSSelectorFromString(@"isConnected");
		if (insp == nil || ![insp respondsToSelector:show] || ![insp respondsToSelector:connected]) return false;
		((void (*)(id, SEL))objc_msgSend)(insp, show);
		moaDetachInspector(wv);
		return ((BOOL (*)(id, SEL))objc_msgSend)(insp, connected);
	}
}

void moaPaneSetZoom(void *p, double zoom) {
	@autoreleasepool {
		WKWebView *wv = ((MoaPane *)p)->webView;
		// pageZoom is browser zoom: the page lays out for the wider viewport
		// it gives, so media queries and vw units follow it. macOS 11+ only;
		// before that the pane simply doesn't zoom.
		if (@available(macOS 11.0, *)) wv.pageZoom = zoom > 0 ? zoom : 1;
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
