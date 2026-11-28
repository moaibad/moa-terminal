// Pure menu-answering logic, with the terminal behind a small interface so
// it can be tested without xterm. Many of these menus are safety dialogs
// (folder trust, permission bypass), so every step re-reads the screen and
// gives up at the first disagreement instead of guessing.
// Only a type import, so node can run the tests without resolving modules.
import type { Menu } from "./menuparse";

export interface MenuScreen {
  /** The menu on screen now (parseMenu of the last lines), or null. */
  read(): Menu | null;
  /** Raw keystrokes to the TUI. */
  write(data: string): void;
  arrow(dir: "up" | "down"): string;
  sleep(ms: number): Promise<void>;
}

/** Same question and the same options in the same order. */
export function sameMenu(a: Menu, b: Menu): boolean {
  return a.title === b.title && a.options.length === b.options.length && a.options.every((o, i) => o === b.options[i]);
}

/** Moves the cursor to option `target` of `menu` and presses Enter only when
 *  the screen still shows that exact menu with the cursor on `target`.
 *  Returns false (pressing nothing more) as soon as the screen disagrees. */
export async function selectOnScreen(screen: MenuScreen, menu: Menu, target: number): Promise<boolean> {
  if (target < 0 || target >= menu.options.length) return false;
  for (let tries = 0; tries < 4; tries++) {
    const now = screen.read();
    // A different dialog may have replaced the one on the card: its option
    // at the same index could mean something else entirely.
    if (!now || !sameMenu(now, menu)) return false;
    const delta = target - now.cursor;
    if (delta === 0) {
      screen.write("\r");
      return true;
    }
    screen.write(screen.arrow(delta > 0 ? "down" : "up").repeat(Math.abs(delta)));
    await screen.sleep(300);
  }
  return false;
}
