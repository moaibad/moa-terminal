// Picks an option of a TUI selection menu the way a user would: arrow keys,
// then Enter — but only after re-reading the screen confirms it still shows
// the same menu with the cursor on the chosen option (see menuselect.ts).
import { tabs } from "../tabs/store.svelte";
import { terminals } from "../terminal/terminal";
import { parseMenu, type Menu } from "./menuparse";
import { selectOnScreen, stepBackOnScreen, toggleOnScreen, writeInOnScreen, type MenuScreen, type WriteInKind } from "./menuselect";

export { parseMenu, type Menu };

// How each agent's write-in row answers, which no screen says before a key
// is pressed — and on claude the wrong first key picks the row instead of
// opening anything. Read off the real TUIs (docs/features/prompts.md); an
// agent that isn't here keeps its write-in row, answered in the terminal.
const writeInKinds: Record<string, WriteInKind> = {
  claude: "inline", // the row is typed into where it stands
  agy: "field", // Enter opens "Your answer:" under the list
};

/** Whether the chat can type into this agent's write-in row at all. */
export function writeInKind(sessionId: string): WriteInKind | null {
  const p = tabs.sessions.find((s) => s.id === sessionId)?.provider ?? "";
  return writeInKinds[p] ?? null;
}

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

/** Answers through the menu's write-in row, with `wanted` ticked first. */
export function writeIn(sessionId: string, menu: Menu, text: string, wanted: number[]): Promise<boolean> {
  const kind = writeInKind(sessionId);
  if (!kind) return Promise.resolve(false);
  return writeInOnScreen(screenOf(sessionId), menu, text, kind, wanted);
}

/** Goes back to step `target` of a form on screen, with the agent's own
 *  back key. Only a step already answered can be reached: the one on screen
 *  is moved past by answering it. */
export function stepBack(sessionId: string, menu: Menu, target: number): Promise<boolean> {
  return stepBackOnScreen(screenOf(sessionId), menu, target);
}
