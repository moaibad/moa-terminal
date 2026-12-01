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
  arrow(dir: "up" | "down" | "left" | "right"): string;
  sleep(ms: number): Promise<void>;
}

/** How an agent's write-in row answers. claude edits the row where it
 *  stands, agy opens a field under the list — and the wrong first key
 *  answers the question instead of opening anything, so this is taken from
 *  which agent is running, not guessed from the screen. */
export type WriteInKind = "inline" | "field";

/** Same question and the same options in the same order. */
export function sameMenu(a: Menu, b: Menu): boolean {
  return a.title === b.title && a.options.length === b.options.length && a.options.every((o, i) => o === b.options[i]);
}

/** How far the cursor can travel: onto the row that sends the menu, where
 *  the list draws one. */
function lastRow(menu: Menu): number {
  return menu.submit >= 0 ? menu.submit : menu.options.length - 1;
}

/** Moves the cursor onto `target`, pressing nothing else. Returns the menu
 *  as last read (cursor on target), or null as soon as the screen disagrees:
 *  a different dialog may have replaced the one on the card, and its option
 *  at the same index could mean something else entirely. */
async function moveTo(screen: MenuScreen, menu: Menu, target: number): Promise<Menu | null> {
  if (target < 0 || target > lastRow(menu)) return null;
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

/** Sends the menu as it stands. A list that draws its own row for it is
 *  sent from that row: claude's Enter anywhere else only ticks the row
 *  under the cursor, which is how an answer went out empty. Everything
 *  else is sent by Enter where the cursor is — agy says so itself, in the
 *  footer: "enter Submit All". */
async function send(screen: MenuScreen, menu: Menu): Promise<boolean> {
  if (menu.submit >= 0 && !(await moveTo(screen, menu, menu.submit))) return false;
  screen.write("\r");
  return true;
}

/** Goes back to an earlier step of a form, with the key the agent's own
 *  screen offers (claude draws "←" over its tabs, agy's footer says
 *  "← Back"). Backwards only: a step further on is reached by answering the
 *  one on screen, and agy names no key for it.
 *
 *  Every hop must land on a different question. A screen that didn't change
 *  means the key did nothing there, and pressing it again would be guessing
 *  at a TUI moa doesn't know. */
export async function stepBackOnScreen(screen: MenuScreen, menu: Menu, target: number): Promise<boolean> {
  const st = menu.steps;
  if (!st?.back || target < 0 || target >= st.at - 1) return false;
  let seen = menu;
  for (let hop = st.at - 1 - target; hop > 0; hop--) {
    screen.write(screen.arrow("left"));
    await screen.sleep(350);
    const now = screen.read();
    if (!now?.steps || now.steps.count !== st.count || sameMenu(now, seen)) return false;
    seen = now;
  }
  return true;
}

/** Moves the cursor to option `target` of `menu` and presses Enter only when
 *  the screen still shows that exact menu with the cursor on `target`.
 *  Returns false (pressing nothing more) as soon as the screen disagrees. */
export async function selectOnScreen(screen: MenuScreen, menu: Menu, target: number): Promise<boolean> {
  if (!(await moveTo(screen, menu, target))) return false;
  screen.write("\r");
  return true;
}

/** Ticks exactly the options in `wanted`, pressing nothing that sends the
 *  menu. Each row is toggled with Space, from what the screen says it is
 *  now, so a row already as asked is left alone. */
async function tickRows(screen: MenuScreen, menu: Menu, wanted: number[]): Promise<boolean> {
  const want = new Set(wanted);
  for (let i = 0; i < menu.options.length; i++) {
    if (i === menu.writeIn) continue; // not a checkbox: it is a field or an editable row
    const now = screen.read();
    if (!now || !sameMenu(now, menu)) return false;
    if (want.has(i) === now.checks[i]) continue;
    if (!(await moveTo(screen, menu, i))) return false;
    screen.write(" ");
    await screen.sleep(300);
  }
  return true;
}

/** Ticks exactly the options in `wanted` and sends the menu. Pressing Enter
 *  alone on such a menu is what sent an empty answer. */
export async function toggleOnScreen(screen: MenuScreen, menu: Menu, wanted: number[]): Promise<boolean> {
  if (!menu.multiple) return false;
  if (!(await tickRows(screen, menu, wanted))) return false;
  const now = screen.read();
  if (!now || !sameMenu(now, menu)) return false;
  return send(screen, now);
}

// What a write-in field looks like once it is open. agy draws "Your answer:"
// under the list and swaps its footer to "enter Submit · esc Back".
const fieldOpen = /(^|\s)(your )?answer\s*:|\benter\s+submit\b/i;

/** Answers through the menu's write-in row. What the card ticked goes in
 *  first: agy's field is sent with the same Enter that submits the whole
 *  form, so a tick after it would come too late.
 *
 *  Newlines are flattened, since one would send the field early. */
export async function writeInOnScreen(
  screen: MenuScreen,
  menu: Menu,
  text: string,
  kind: WriteInKind,
  wanted: number[] = [],
): Promise<boolean> {
  const said = text.replace(/[\r\n]+/g, " ").trim();
  if (menu.writeIn < 0 || !said) return false;
  if (menu.multiple && !(await tickRows(screen, menu, wanted))) return false;
  const at = screen.read();
  if (!at || !sameMenu(at, menu)) return false;
  if (!(await moveTo(screen, at, at.writeIn))) return false;
  return kind === "inline" ? inline(screen, at, said) : field(screen, at, said);
}

/** claude: the row is typed into where it stands, and the text becomes its
 *  label. Nothing opens, and Enter on that row only ticks it — so the menu
 *  is sent afterwards like any other. */
async function inline(screen: MenuScreen, menu: Menu, said: string): Promise<boolean> {
  if (menu.multiple && !menu.checks[menu.writeIn]) {
    screen.write("\r");
    await screen.sleep(300);
    const ticked = screen.read();
    if (!ticked?.checks[menu.writeIn]) return false;
  }
  const was = menu.options[menu.writeIn];
  screen.write(said);
  await screen.sleep(300);
  const now = screen.read();
  // The row carries the answer now, so the menu it belongs to is the one
  // just read; a row that didn't change means the text went nowhere.
  if (!now || now.options.length !== menu.options.length || now.options[menu.writeIn] === was) return false;
  return send(screen, now);
}

/** agy: Enter opens a field under the list — which stays on screen, so a
 *  guard on "the menu is gone" refused to type and left the field waiting.
 *  What counts is the field showing itself, or failing that the screen
 *  changing at all; a screen that didn't move means the Enter did nothing
 *  and the text would go to the menu. The field's own Enter submits. */
async function field(screen: MenuScreen, menu: Menu, said: string): Promise<boolean> {
  const before = screen.tail().join("\n");
  screen.write("\r");
  await screen.sleep(400);
  const after = screen.tail();
  if (!after.some((l) => fieldOpen.test(l)) && after.join("\n") === before) return false;
  screen.write(said);
  await screen.sleep(150);
  screen.write("\r");
  return true;
}
