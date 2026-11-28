import type { Terminal } from "@xterm/xterm";

// Windows Terminal style: Ctrl+C copies when text is selected, otherwise it
// is an interrupt for the agent. Ctrl+V pastes (the browser fires a paste
// event xterm handles, with bracketed paste when the TUI asks for it).
// Returning false = "xterm, ignore this key".
export function keyHandler(term: Terminal) {
  return (ev: KeyboardEvent): boolean => {
    if (ev.type !== "keydown") return true;
    const key = ev.key.toLowerCase();
    const ctrl = ev.ctrlKey && !ev.altKey && !ev.metaKey;
    if (ctrl && key === "c" && (ev.shiftKey || term.hasSelection())) {
      if (term.hasSelection()) {
        void navigator.clipboard.writeText(term.getSelection());
        term.clearSelection();
      }
      ev.preventDefault();
      return false;
    }
    if (ctrl && key === "v") return false;
    // App-level shortcuts must reach the window handler, not the PTY.
    if (ctrl && key === "tab") return false;
    if (ctrl && ev.shiftKey && (key === "b" || key === "m")) return false;
    return true;
  };
}
