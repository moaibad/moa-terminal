// The Objective-C side of the macOS Browser pane (view_darwin.m), seen from
// Go as plain C so the cgo preamble needs no Objective-C. A pane is an
// opaque, retained MoaPane*; every function runs on the main thread.

#ifndef MOA_WEBPANE_VIEW_DARWIN_H
#define MOA_WEBPANE_VIEW_DARWIN_H

#include <stdbool.h>
#include <stdint.h>

// moaPaneCreate makes a hidden WKWebView over moa's own in nsWindow's
// content view. handle routes its callbacks to the Go view; storeID is a
// UUID string naming its data store. NULL when the window has no content
// view.
void *moaPaneCreate(uintptr_t nsWindow, uintptr_t handle, const char *script, const char *storeID);

// moaPaneSetFrame places the pane at a rectangle in CSS pixels of moa's page
// and zooms its page (1: no zoom). The zoom goes on first, so the frame is
// the last thing to change and WebKit lays the page out for the final size.
void moaPaneSetFrame(void *pane, double x, double y, double width, double height, double zoom);
void moaPaneSetHidden(void *pane, int hidden);

// moaPaneSetHoles cuts n holes out of the pane, each five doubles (x, y,
// width, height, corner radius) in CSS pixels from its top left. Through a
// hole moa's own page shows and takes the mouse; n = 0 fills them again.
void moaPaneSetHoles(void *pane, const double *holes, int n);

void moaPaneLoad(void *pane, const char *url);
void moaPaneEval(void *pane, const char *js);

// moaPaneSetZoom scales the page like Safari's View > Zoom (1: no zoom).
void moaPaneSetZoom(void *pane, double zoom);

// moaPaneDevTools opens Web Inspector on the pane's page, and reports
// whether it connected: there is no public WebKit call for it.
bool moaPaneDevTools(void *pane);

// moaPaneSnapshot answers once, through goPaneSnapshot with the same handle.
void moaPaneSnapshot(void *pane, uintptr_t handle);

// moaPaneClose takes the pane off the window and releases it; no callback
// reaches Go for it afterwards (a pending snapshot still answers).
void moaPaneClose(void *pane);

#endif
