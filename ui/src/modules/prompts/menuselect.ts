// Pure menu-answering logic, with the terminal behind a small interface so
// it can be tested without xterm. Many of these menus are safety dialogs
// (folder trust, permission bypass), so every step re-reads the screen and
// gives up at the first disagreement instead of guessing.
// Only a type import, so node can run the tests without resolving modules.
import type { Menu } from "./menuparse";

export interface MenuScreen {
  /** The menu on screen now (parseMenu of the last lines), or null. */
  read(): Menu | null;
  /** The screen's last lines, for what a parsed menu can't say: whether a
   *  write-in field opened under it. */
  tail(): string[];
  /** Raw keystrokes to the TUI. */
  write(data: string): void;
  arrow(dir: "up" | "down"): string;
  sleep(ms: number): Promise<void>;
}

/** Same question and the same options in the same order. */
export function sameMenu(a: Menu, b: Menu): boolean {
  return a.title === b.title && a.options.length === b.options.length && a.options.every((o, i) => o === b.options[i]);
}

/** Moves the cursor onto `target`, pressing nothing else. Returns the menu
 *  as last read (cursor on target), or null as soon as the screen disagrees:
 *  a different dialog may have replaced the one on the card, and its option
 *  at the same index could mean something else entirely. */
async function moveTo(screen: MenuScreen, menu: Menu, target: number): Promise<Menu | null> {
  if (target < 0 || target >= menu.options.length) return null;
  for (let tries = 0; tries < 4; tries++) {
    const now = screen.read();
    if (!now || !sameMenu(now, menu)) return null;
    const delta = target - now.cursor;
    if (delta === 0) return now;
    screen.write(screen.arrow(delta > 0 ? "down" : "up").repeat(Math.abs(delta)));
    await screen.sleep(300);
  }
  return null;
}

/** Moves the cursor to option `target` of `menu` and presses Enter only when
 *  the screen still shows that exact menu with the cursor on `target`.
 *  Returns false (pressing nothing more) as soon as the screen disagrees. */
export async function selectOnScreen(screen: MenuScreen, menu: Menu, target: number): Promise<boolean> {
  if (!(await moveTo(screen, menu, target))) return false;
  screen.write("\r");
  return true;
}

/** Ticks exactly the options in `wanted` and sends the menu. Each row is
 *  toggled with Space, from what the screen says it is now, so a row
 *  already as asked is left alone; Enter then sends what is ticked.
 *  Pressing Enter alone on such a menu is what sent an empty answer. */
export async function toggleOnScreen(screen: MenuScreen, menu: Menu, wanted: number[]): Promise<boolean> {
  if (!menu.multiple) return false;
  const want = new Set(wanted);
  for (let i = 0; i < menu.options.length; i++) {
    if (i === menu.writeIn) continue; // not a checkbox: it opens a field
    const now = screen.read();
    if (!now || !sameMenu(now, menu)) return false;
    if (want.has(i) === now.checks[i]) continue;
    if (!(await moveTo(screen, menu, i))) return false;
    screen.write(" ");
    await screen.sleep(300);
  }
  const last = screen.read();
  if (!last || !sameMenu(last, menu)) return false;
  screen.write("\r");
  return true;
}

// What a write-in field looks like once it is open. agy draws "Your answer:"
// under the list and swaps its footer to "enter Submit · esc Back".
const fieldOpen = /(^|\s)(your )?answer\s*:|\benter\s+submit\b/i;

/** Answers through the menu's write-in row: Enter opens its field, then the
 *  text is typed and sent. Newlines are flattened, since one would send the
 *  field early.
 *
 *  The menu staying on screen says nothing: agy keeps its list and puts the
 *  field under it, so a guard on "the menu is gone" refused to type and
 *  left the field waiting. What counts is the field showing itself, or
 *  failing that the screen changing at all; a screen that didn't move means
 *  the Enter did nothing and the text would go to the menu. */
export async function writeInOnScreen(screen: MenuScreen, menu: Menu, text: string, wanted: number[] = []): Promise<boolean> {
  const said = text.replace(/[\r\n]+/g, " ").trim();
  if (menu.writeIn < 0 || !said) return false;
  if (!(await moveTo(screen, menu, menu.writeIn))) return false;
  const before = screen.tail().join("\n");
  screen.write("\r");
  await screen.sleep(400);
  const after = screen.tail();
  if (!after.some((l) => fieldOpen.test(l)) && after.join("\n") === before) return false;
  screen.write(said);
  await screen.sleep(150);
  screen.write("\r");
  await screen.sleep(400);
  // On a checkbox menu that Enter only puts the text into the list, as one
  // more row, ticked -- the menu itself still has to be sent. So the answer
  // came back to the card as "Send 1" instead of going out. The row that
  // was the field is kept ticked, and whatever the card ticked goes with it.
  const now = screen.read();
  if (!now?.multiple) return true;
  if (now.options[menu.writeIn] === menu.options[menu.writeIn]) return false; // the text never landed
  return toggleOnScreen(screen, now, [...new Set([...wanted, menu.writeIn])]);
}
