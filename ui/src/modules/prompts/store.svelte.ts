import { rpc } from "../../core/rpc";
import type { Prompt, PromptsUpdate } from "../../core/types";
import { onConnected } from "../connection/store.svelte";
import { onSessionRemoved, tabs } from "../tabs/store.svelte";
import { terminals } from "../terminal/terminal";
import { inputBoxShown, looksLikePrompt } from "./detect";
import { parseMenu, selectOption, stepBack, toggleOptions, writeIn, type Menu } from "./menu";

// What the agent waits on the user for. The chat view shows it as a card
// above the chat bar; the terminal view needs nothing, the TUI shows it.
export interface PromptState {
  structured: Prompt[];
  needsInput: boolean; // from hooks (claude Notification)
  detected: boolean; // the bottom of the screen looks like a menu/dialog
  menu: Menu | null; // its options, when they could be read
  sig: string; // what the detected prompt looks like, to recognise it again
  dismissed: string; // sig of the prompt whose card the user hid
  busy: boolean; // a menu answer is being keyed in
  answering: string; // id of the structured prompt being answered
  error: string;
}

export const prompts = $state<Record<string, PromptState>>({});
const watched = new Set<string>();

function state(id: string): PromptState {
  if (!prompts[id]) prompts[id] = { structured: [], needsInput: false, detected: false, menu: null, sig: "", dismissed: "", busy: false, answering: "", error: "" };
  return prompts[id];
}

function cardHidden(p: PromptState): boolean {
  return p.dismissed !== "" && p.dismissed === p.sig;
}

/** The card to show: "question": structured options; "menu": options read
 *  from the screen; "waiting": something only the terminal can answer. */
export function askKind(id: string): "question" | "menu" | "waiting" | null {
  const p = prompts[id];
  if (!p) return null;
  if (p.structured.length) return "question";
  if (p.detected && !cardHidden(p)) return p.menu ? "menu" : "waiting";
  if (p.needsInput) return "waiting";
  return null;
}

/** Whether the chat bar must wait. Unlike the card this ignores Dismiss:
 *  while a menu is still on screen, Enter from the chat bar would accept
 *  its default option (that is how a folder trust got accepted once). */
export function inputBlock(id: string): "menu" | "waiting" | null {
  const p = prompts[id];
  if (!p || p.structured.length) return null;
  if (p.detected) return p.menu ? "menu" : "waiting";
  if (p.needsInput) return "waiting";
  return null;
}

export function watchPrompts(id: string) {
  if (watched.has(id)) return;
  watched.add(id);
  void rpc.call<PromptsUpdate>("prompts.get", { id }).then(apply).catch(() => {});
}

function apply(u: PromptsUpdate) {
  const p = state(u.sessionId);
  p.structured = u.prompts ?? [];
  p.needsInput = u.needsInput;
  if (p.answering && !p.structured.some((x) => x.id === p.answering)) p.answering = "";
}

/** Answers a structured prompt. Returns false when nothing was sent (another
 *  answer is in flight) or the daemon refused it. */
export async function answer(id: string, prompt: Prompt, optionId = "", text = "", answers?: string[][]): Promise<boolean> {
  const p = state(id);
  // Answers are typed into the TUI (claude: the option's digit), so a
  // second click before the prompt goes away would type a second digit.
  if (p.answering) return false;
  p.answering = prompt.id;
  p.error = "";
  try {
    await rpc.call("prompts.answer", { sessionId: id, promptId: prompt.id, optionId, text, answers });
    // Stays disabled until prompts.update drops the prompt; the timeout only
    // covers an update that never comes.
    setTimeout(() => prompts[id]?.answering === prompt.id && (prompts[id].answering = ""), 5000);
    return true;
  } catch (e) {
    p.answering = "";
    p.error = e instanceof Error ? e.message : String(e);
    return false;
  }
}

const CHANGED = "The menu changed before it could be answered. Answer it in the terminal.";

/** Runs one answering pass over the menu on screen, under p.busy. */
async function keyIn(id: string, run: (menu: Menu) => Promise<boolean>, whenNot = CHANGED) {
  const p = state(id);
  if (!p.menu || p.busy) return;
  p.busy = true;
  p.error = "";
  try {
    if (!(await run(p.menu))) p.error = whenNot;
  } finally {
    p.busy = false;
  }
}

/** Picks option `index` of the menu on screen (verified before Enter). */
export function pickMenu(id: string, index: number) {
  return keyIn(id, (menu) => selectOption(id, menu, index));
}

/** Ticks exactly `picks` on a checkbox menu and sends it. Enter alone on
 *  such a menu sends whatever is ticked, which was nothing. */
export function confirmMenu(id: string, picks: number[]) {
  return keyIn(id, (menu) => toggleOptions(id, menu, picks));
}

/** Answers through the menu's write-in row: its field, then the text. */
export function writeInMenu(id: string, text: string, picks: number[] = []) {
  return keyIn(
    id,
    (menu) => writeIn(id, menu, text, picks),
    "The write-in field didn't open, so nothing was typed. Answer it in the terminal.",
  );
}

/** Reopens an earlier step of a form on screen, with the agent's own back
 *  key. The step on screen is moved past by answering it, never by this. */
export function backMenu(id: string, target: number) {
  return keyIn(id, (menu) => stepBack(id, menu, target), "That step couldn't be reopened. Go back in the terminal.");
}

/** Hides the card only. The menu is still on screen, so the chat bar keeps
 *  waiting (see inputBlock); the card comes back if a different prompt
 *  shows up. */
/** Presses Esc in the tab's terminal, on the user's click only: it closes a
 *  panel (claude's /usage, /status) or cancels a menu. */
export async function pressEsc(id: string) {
  const p = state(id);
  p.error = "";
  try {
    await rpc.call("input.keys", { sessionId: id, keys: ["esc"] });
  } catch (e) {
    p.error = e instanceof Error ? e.message : String(e);
  }
}

export function dismiss(id: string) {
  const p = state(id);
  if (p.detected) p.dismissed = p.sig;
  if (p.needsInput) void rpc.call("prompts.dismiss", { id }).catch(() => {});
}

// Only the bottom lines decide: menus and their key hints render there,
// while the agent's own answer text (which may mention "↑/↓" or "Enter")
// sits above. Lines that have something on them, as the daemon counts
// them — a frame padded with blank rows made the window shorter here than
// there, and hid the menu moa was looking for.
function detect(id: string): boolean {
  const p = state(id);
  const tail = terminals.screenLines(id, 6);
  p.detected = !inputBoxShown(terminals.screenTail(id, 48)) && looksLikePrompt(tail);
  // Every menu, folder trust included, waits for the user: nothing is
  // answered on their behalf.
  p.menu = p.detected ? parseMenu(terminals.screenTail(id, 30)) : null;
  p.sig = !p.detected ? "" : p.menu ? JSON.stringify([p.menu.title, p.menu.options]) : tail.join("\n");
  if (!p.detected) p.dismissed = "";
  return p.detected;
}

/** Re-reads the screen right before the chat bar sends: detection lags
 *  behind output, and a TUI that keeps redrawing may never go quiet.
 *  Returns why sending must wait, or "" when the screen shows no prompt. */
export async function screenBlocks(id: string): Promise<string> {
  terminals.ensure(id);
  await terminals.flush(id);
  if (!terminals.lastData(id)) return "The agent's screen hasn't loaded yet. Try again in a moment.";
  if (!detect(id)) return "";
  return "A menu or dialog is open in the terminal. Answer it first: Enter would pick its default option.";
}

// Detection runs for the active tab once output goes quiet, and every
// so often while it keeps streaming (a spinner or clock never goes quiet).
const lastChecked = new Map<string, { data: number; at: number }>();
function detectTick() {
  const id = tabs.activeId;
  if (!id) return;
  const last = terminals.lastData(id);
  if (!last) return;
  const now = Date.now();
  const prev = lastChecked.get(id);
  if (prev?.data === last) return;
  if (now - last < 700 && prev && now - prev.at < 1500) return;
  lastChecked.set(id, { data: last, at: now });
  detect(id);
}

export function initPrompts() {
  rpc.on("prompts.update", apply);
  onSessionRemoved((id) => {
    watched.delete(id);
    lastChecked.delete(id);
    delete prompts[id];
  });
  onConnected(() => {
    const again = [...watched];
    watched.clear();
    for (const id of again) watchPrompts(id);
  });
  setInterval(detectTick, 400);
}
