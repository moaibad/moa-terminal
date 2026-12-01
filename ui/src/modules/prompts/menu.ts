// Picks an option of a TUI selection menu the way a user would: arrow keys,
// then Enter — but only after re-reading the screen confirms it still shows
// the same menu with the cursor on the chosen option (see menuselect.ts).
import { terminals } from "../terminal/terminal";
import { parseMenu, type Menu } from "./menuparse";
import { selectOnScreen, toggleOnScreen, writeInOnScreen, type MenuScreen } from "./menuselect";

export { parseMenu, type Menu };

function screenOf(sessionId: string): MenuScreen {
  return {
    read: () => parseMenu(terminals.screenTail(sessionId, 30)),
    tail: () => terminals.screenTail(sessionId, 30),
    write: (d) => terminals.write(sessionId, d),
    arrow: (dir) => terminals.arrow(sessionId, dir),
    sleep: (ms) => new Promise((r) => setTimeout(r, ms)),
  };
}

/** Moves the cursor to option `target` and presses Enter once confirmed.
 *  Returns false (and presses nothing more) if the screen disagrees or the
 *  tab is gone. */
export function selectOption(sessionId: string, menu: Menu, target: number): Promise<boolean> {
  return selectOnScreen(screenOf(sessionId), menu, target);
}

/** Ticks exactly `wanted` on a checkbox menu and sends it. */
export function toggleOptions(sessionId: string, menu: Menu, wanted: number[]): Promise<boolean> {
  return toggleOnScreen(screenOf(sessionId), menu, wanted);
}

/** Answers through the menu's write-in row. On a checkbox menu the text
 *  joins `wanted` as one more tick, and the menu is sent after it. */
export function writeIn(sessionId: string, menu: Menu, text: string, wanted: number[]): Promise<boolean> {
  return writeInOnScreen(screenOf(sessionId), menu, text, wanted);
}
