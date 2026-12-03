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
- the **screen** a visitor is taken to have and the **zoom they set in their own browser**: together they are the viewport the page lays out for, named in a read-out beside them (**The viewport** below);
- **developer tools**: on Windows, WebView2's own call. On macOS, WebKit has never published one, so the button goes through `_WKInspector`, the SPI Safari itself uses — which only works because the view's preferences have **developer extras** on. That is the setting moa was missing: `inspectable` (macOS 13.3+) only lets Safari attach from outside, while developer extras is what puts **Inspect Element** in the page's own right-click menu and lets the inspector connect at all ([findings.md](../dev/findings.md)). It opens **detached**, in a window of its own as on Windows: attached, WebKit makes room by resizing the view it inspects, and since moa places the pane itself rather than letting its superview do it, a docked inspector covers moa's own UI and leaves the page stretched across the window. Detaching has to be asked for on a later turn of the run loop than `show`, and the pane's frame put back afterwards, neither of which is obvious — [findings.md](../dev/findings.md) has the measurements. Each hop is asked for before it is taken, and `isConnected` answers at once, so `BrowserDevTools` can report back: a macOS where this stops working gets a toolbar line naming right click and the ↗ button, instead of a button that does nothing in silence;
- **pick an element** (a pointer icon): `page.js` outlines it, then the chat bar gets one pill reading like its opening tag (`<div class="empty">`, as Claude Code shows it). Its details (selector, text, attributes, HTML, the siblings around it marked `<!-- SELECTED -->`, main computed styles, as a `.md`) and a cropped picture are sent as attachment files the agent reads, not pasted into the message. A click on the pill shows them ("Included with your message": the picture, tag and text, "Show N more details" for the rest);
- a **screenshot** into the chat bar, as an image tile (images sit in a row of their own above the pills; a click zooms in);
- **fullscreen**: the pane covers the chat and terminal below the tab bar, the sidebar and tabs stay. It covers rather than replaces them, with a spacer keeping its place, so the agent's terminal is never resized by it. A picked element (once picked, not when picking starts) and a screenshot leave it, since they land in the chat bar;
- **console** warnings and errors, with "Errors to the chat bar";
- DevTools; open in the system browser.

**The viewport** is worked out in [`viewport.ts`](../../ui/src/modules/browser/viewport.ts) from three things, of which only the first two are picked by hand.

- **The screen** (Fit, Desktop, Laptop, Small laptop, Tablet, Phone) is a **viewport** figure, not a monitor: `1920 × 937`, not `1920 × 1080`. The browser's own chrome is already taken off, the way DevTools quotes a viewport — Chrome or Safari maximized with no bookmarks bar, which would cost another ~35 px. The numbers in `SCREENS` are a convention moa picks once, not a measurement of any one machine. **Fit** emulates nothing: the pane's own room is the screen.
- **The zoom** (50%…200%) is the visitor's, the one they set with Ctrl/⌘ +, so it **divides their viewport** instead of magnifying the picture: a 1920 screen at 125% lays out as 1536 CSS pixels, at 150% as 1280. That is the whole reason it is here. A visitor on a 1080p monitor at 150% falls into a site's 1280 breakpoints, and moa's old zoom — which only drew the same 1920 layout smaller, viewport untouched — could never show it.
- **The scale** is moa's own and nobody picks it: the view is drawn at the size it would take on the visitor's screen, shrunk by whatever it took to fit the pane (never above 1), and centered in what is left over. The read-out names the viewport in force and, when it had to shrink, by how much: `1536 × 750 · 81%`.

The view **is** the viewport — the page's `innerHeight` is the view's height divided by the page zoom — so the screen has to fit the pane whole. moa cannot hand a page 937 px of height and show only 800 of them, and a view hanging out of the slot would draw over moa's own UI. That is also why the view is derived from the viewport rather than from the screen, and left fractional: the `view ÷ scale` the page works out for itself then lands back on exactly the viewport asked for, so a breakpoint at 1536 is tested at 1536 and not at 1535.

The page zoom is the view's own (`pageZoom` on macOS, the controller's zoom factor on Windows), not CSS, so media queries and `vw` follow it. It travels **with the placement** (`BrowserShow`) and is applied before the new frame, so the page only ever lays out for the size it ends up with: told to zoom and resized in two calls, it laid out for the size it had in between and kept it, drawing small in the corner of the view. For the same reason a screen or zoom pick moves the view that is already there instead of taking it off screen and back. WebView2 drops its zoom factor when a page of another origin loads, so the UI asks for it again after every load. A page a zoom is picked for before it exists (an agent's) opens with it.

**What it cannot emulate:** `devicePixelRatio` and the scrollbar. A real browser at 125% reports a DPR 1.25 times the screen's; here the one zoom knob there is has already gone on fitting the viewport into the pane, so the DPR stays the host's (2 on a retina Mac) and `srcset` picks by that. macOS overlay scrollbars take no width where Windows takes ~15 px. Neither is reachable without CDP.

**Page script:** `page.js` is injected at document start in every page. It reports the address and title, captures console errors, and answers snapshot, click, fill and pick, all by `postMessage` (chrome.webview on Windows, a "moa" message handler on macOS).

**Agents drive it:** `moa_daemon browser [--session ID] open URL | snapshot | click REF | fill REF TEXT | screenshot [FILE] | back | forward | reload`.
- The session defaults to `$MOA_SESSION_ID`, set in every tab.
- The command calls `browser.act`. The daemon broadcasts `browser.request`, and the window acts and answers with `browser.reply` (30 s timeout, an error at once when no window is connected).
- `snapshot` numbers the page's controls for `click` and `fill`.
- An agent's path goes to the session's dev server.
- The page never opens or moves for an agent: a dot on the Browser button tells the user.
- Under Git Bash (claude's Bash tool on Windows), MSYS rewrites a `/path` argument to `C:/Program Files/Git/path`; the command turns it back with `cygpath -u`.
- The agent is told the command exists by the agent kit ([agents.md](../system/agents.md)); without that it never looks for it.
