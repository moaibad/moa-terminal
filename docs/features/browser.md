# Browser pane

A session's pages, next to its chat or terminal (**Browser** in the tab bar, or Ctrl/⌘+Shift+P). The pane can be resized, and its width is remembered.

**The native view** (`app/webpane`): a second native web view placed inside moa's window, one per session. It lives as long as the session, so switching tabs keeps the page and its state.
- **Windows:** a WebView2 controller, a child of moa's HWND, made with `go-webview2` (Wails' own binding is internal). It uses its own environment and profile in `~/.moa/browser`, so pages get no Wails bridge and no daemon token. go-webview2 wraps neither `CallDevToolsProtocolMethod` nor the controller's `Close`, so they are called through the WebView2 COM vtable (slots documented in `view_windows.go`). A screenshot is `Page.captureScreenshot`. A hidden WebView2 stops drawing and its capture never finishes, so a capture of an unshown page (an agent's) briefly shows it outside the window's client area.
- **macOS:** a WKWebView added over Wails' view (cgo, `view_darwin.m`). Untested so far: written on Windows, it still needs a first build and run on a Mac. WebKit has no public way to pick its data folder: on macOS 14+ the pane has its own data store (`dataStoreForIdentifier:`), which lives under `~/Library/WebKit`; older macOS shares the app's store.
- **Placement:** the UI leaves an empty spot and sends its rectangle (CSS pixels plus devicePixelRatio) on every layout change, and the view is placed there. A native view draws over the whole page, so while one of moa's menus, dialogs or popovers reaches into the pane, the view is taken off screen (`overlays.ts`).

**Ports:** `ports.list` lists the TCP ports the session's processes listen on, except the agent's own. The session's root process is the agent (or a terminal tab's shell): its sockets are left out, and so are those of its helpers carrying its executable's name (agy's server, opencode's API). The pane had opened those as if they were dev servers. Under a shell or runtime root (powershell, cmd, node, python…) only the root's own sockets go, since a node dev server may run under node.
- Windows: the session's Job Object members, then `GetExtendedTcpTable`.
- macOS: the process tree, then `lsof`.

The pane loads the first port by itself (or the one remembered with "Always" for the project) and polls every 2 s while it shows.

**Toolbar:**
- back, forward, reload;
- an address bar: a path of the page's site, `localhost:3000`, a host, a URL, or words to search;
- the dev server port;
- width (Fit, Desktop 1920, Laptop 1280, Tablet 768, Phone 390, centered);
- zoom (Fit, 33%…200%): the view's own zoom (`pageZoom` on macOS, the controller's zoom factor on Windows), not CSS, so the page lays out for the viewport it gives and media queries and `vw` follow it. **Fit** scales a picked width down until it fits — how Desktop 1920 stays readable in a pane 520 px wide — and never zooms in. A page a zoom is picked for before it exists (an agent's) opens with it. The zoom travels **with the placement** (`BrowserShow`) and is applied before the new frame, so the page only ever lays out for the size it ends up with: told to zoom and resized in two calls, it laid out for the size it had in between and kept it, drawing small in the corner of the view. For the same reason a width or zoom pick moves the view that is already there instead of taking it off screen and back. WebView2 drops its zoom factor when a page of another origin loads, so the UI asks for it again after every load;
- **pick an element** (a pointer icon): `page.js` outlines it, then the chat bar gets one pill reading like its opening tag (`<div class="empty">`, as Claude Code shows it). Its details (selector, text, attributes, HTML, the siblings around it marked `<!-- SELECTED -->`, main computed styles, as a `.md`) and a cropped picture are sent as attachment files the agent reads, not pasted into the message. A click on the pill shows them ("Included with your message": the picture, tag and text, "Show N more details" for the rest);
- a **screenshot** into the chat bar, as an image tile (images sit in a row of their own above the pills; a click zooms in);
- **fullscreen**: the pane covers the chat and terminal below the tab bar, the sidebar and tabs stay. It covers rather than replaces them, with a spacer keeping its place, so the agent's terminal is never resized by it. A picked element (once picked, not when picking starts) and a screenshot leave it, since they land in the chat bar;
- **console** warnings and errors, with "Errors to the chat bar";
- DevTools; open in the system browser.

**Page script:** `page.js` is injected at document start in every page. It reports the address and title, captures console errors, and answers snapshot, click, fill and pick, all by `postMessage` (chrome.webview on Windows, a "moa" message handler on macOS).

**Agents drive it:** `moa_daemon browser [--session ID] open URL | snapshot | click REF | fill REF TEXT | screenshot [FILE] | back | forward | reload`.
- The session defaults to `$MOA_SESSION_ID`, set in every tab.
- The command calls `browser.act`. The daemon broadcasts `browser.request`, and the window acts and answers with `browser.reply` (30 s timeout, an error at once when no window is connected).
- `snapshot` numbers the page's controls for `click` and `fill`.
- An agent's path goes to the session's dev server.
- The page never opens or moves for an agent: a dot on the Browser button tells the user.
- Under Git Bash (claude's Bash tool on Windows), MSYS rewrites a `/path` argument to `C:/Program Files/Git/path`; the command turns it back with `cygpath -u`.
- The agent is told the command exists by the agent kit ([agents.md](../system/agents.md)); without that it never looks for it.
