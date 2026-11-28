// Picks an option of a TUI selection menu the way a user would: arrow keys,
// then Enter — but only after re-reading the screen confirms the cursor sits
// on the chosen option, so a misread never answers anything (many of these
// menus are safety dialogs).
import { terminals } from "../terminal/terminal";
import { parseMenu, type Menu } from "./menuparse";

export { parseMenu, type Menu };

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** Moves the cursor to option `target` and presses Enter once confirmed.
 *  Returns false (and presses nothing more) if the screen disagrees. */
export async function selectOption(sessionId: string, menu: Menu, target: number): Promise<boolean> {
  const want = menu.options[target];
  const up = terminals.arrow(sessionId, "up");
  const down = terminals.arrow(sessionId, "down");
  let delta = target - menu.cursor;
  for (let tries = 0; tries < 3; tries++) {
    if (delta !== 0) {
      terminals.write(sessionId, (delta > 0 ? down : up).repeat(Math.abs(delta)));
      await sleep(300);
    }
    const now = parseMenu(terminals.screenTail(sessionId, 30));
    if (!now) return false;
    if (now.options[now.cursor] === want) {
      terminals.write(sessionId, "\r");
      return true;
    }
    const at = now.options.indexOf(want);
    if (at < 0) return false;
    delta = at - now.cursor;
  }
  return false;
}
