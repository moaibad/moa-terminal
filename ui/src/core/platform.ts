// Which desktop moa's window runs on. The UI needs this in four places:
// macOS keeps its own traffic lights (so the title bar draws no buttons and
// pads itself out of their way), it takes ⌘ where Windows takes Ctrl for app
// shortcuts, its terminal copies with ⌘C instead of Ctrl+C, and it has no
// ConPTY for xterm to reflow around.
//
// Read from navigator, not from the Go side: this must also be right in a
// plain browser on the vite dev server, where no Wails runtime answers.

function platformHint(): string {
  // userAgentData is Chromium-only (WebView2 has it, WKWebView does not);
  // navigator.platform is deprecated but still reported everywhere.
  const data = (navigator as { userAgentData?: { platform?: string } }).userAgentData;
  return data?.platform || navigator.platform || navigator.userAgent;
}

const hint = platformHint();

export const isMac = /mac|iphone|ipad|ipod/i.test(hint);
export const isWindows = /win/i.test(hint) && !isMac;

/** The modifier app shortcuts use: ⌘ on macOS, Ctrl everywhere else. */
export function appMod(e: KeyboardEvent | MouseEvent): boolean {
  return isMac ? e.metaKey && !e.ctrlKey : e.ctrlKey && !e.metaKey;
}

/** How to write that modifier in a tooltip. */
export const modLabel = isMac ? "⌘" : "Ctrl+";
