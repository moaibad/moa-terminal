// Picks an option of a TUI selection menu the way a user would: arrow keys,
// then Enter — but only after re-reading the screen confirms it still shows
// the same menu with the cursor on the chosen option (see menuselect.ts).
import { terminals } from "../terminal/terminal";
import { parseMenu, type Menu } from "./menuparse";
import { selectOnScreen } from "./menuselect";

export { parseMenu, type Menu };

/** Moves the cursor to option `target` and presses Enter once confirmed.
 *  Returns false (and presses nothing more) if the screen disagrees or the
 *  tab is gone. */
export function selectOption(sessionId: string, menu: Menu, target: number): Promise<boolean> {
  return selectOnScreen(
    {
      read: () => parseMenu(terminals.screenTail(sessionId, 30)),
      write: (d) => terminals.write(sessionId, d),
      arrow: (dir) => terminals.arrow(sessionId, dir),
      sleep: (ms) => new Promise((r) => setTimeout(r, ms)),
    },
    menu,
    target,
  );
}
