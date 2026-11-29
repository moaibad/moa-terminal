import type { Terminal } from "@xterm/xterm";
import { isMac } from "../../core/platform";

// Copy and paste follow the platform.
//
// Windows, like Windows Terminal: Ctrl+C copies when text is selected,
// otherwise it is an interrupt for the agent, and Ctrl+V pastes.
//
// macOS, like Terminal and iTerm: ⌘C / ⌘V copy and paste, and Ctrl+C is
// always the interrupt — a mac user never means "copy" by it.
//
// Pasting is left to the browser: xterm handles the paste event, with
// bracketed paste when the TUI asks for it.
// Returning false = "xterm, ignore this key".
export function keyHandler(term: Terminal) {
  return (ev: KeyboardEvent): boolean => {
    if (ev.type !== "keydown") return true;
    const key = ev.key.toLowerCase();
    const ctrl = ev.ctrlKey && !ev.altKey && !ev.metaKey;
    const cmd = ev.metaKey && !ev.altKey && !ev.ctrlKey;

    // The copy/paste modifier, and whether the agent may also see the key.
    const edit = isMac ? cmd : ctrl;
    if (edit && key === "c") {
      if (term.hasSelection()) {
        void navigator.clipboard.writeText(term.getSelection());
        term.clearSelection();
        ev.preventDefault();
        return false;
      }
      // On Windows a bare Ctrl+C with nothing selected is the interrupt, so
      // it must reach the agent; ⌘C on macOS never does.
      if (isMac || ev.shiftKey) {
        ev.preventDefault();
        return false;
      }
      return true;
    }
    if (edit && key === "v") return false;

    // App-level shortcuts must reach the window handler, not the PTY. Tab
    // cycling stays on Ctrl even on macOS, where ⌘Tab is the OS switcher.
    if (ctrl && key === "tab") return false;
    if (edit && ev.shiftKey && (key === "b" || key === "m")) return false;
    return true;
  };
}
