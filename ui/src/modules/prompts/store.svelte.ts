import { rpc } from "../../core/rpc";
import type { Prompt, PromptsUpdate } from "../../core/types";
import { onConnected } from "../connection/store.svelte";
import { onSessionRemoved, tabs } from "../tabs/store.svelte";
import { terminals } from "../terminal/terminal";
import { looksLikePrompt } from "./detect";
import { parseMenu, selectOption, type Menu } from "./menu";

// What the agent waits on the user for. The chat view shows it as a card in
// the conversation; the terminal view needs nothing, the TUI shows it.
export interface PromptState {
  structured: Prompt[];
  needsInput: boolean; // from hooks (claude Notification)
  detected: boolean; // a TUI menu at the bottom of the screen
  menu: Menu | null; // its options, when they could be read
  busy: boolean; // a menu answer is being keyed in
  dismissedAt: number; // ignore detection until new output after this
  error: string;
}

export const prompts = $state<Record<string, PromptState>>({});
const watched = new Set<string>();
const trustDone = new Set<string>();

function state(id: string): PromptState {
  if (!prompts[id]) prompts[id] = { structured: [], needsInput: false, detected: false, menu: null, busy: false, dismissedAt: 0, error: "" };
  return prompts[id];
}

/** "question": structured options; "menu": options read from the screen;
 *  "waiting": something only the terminal can answer. */
export function askKind(id: string): "question" | "menu" | "waiting" | null {
  const p = prompts[id];
  if (!p) return null;
  if (p.structured.length) return "question";
  if (p.detected && p.menu) return "menu";
  if (p.needsInput || p.detected) return "waiting";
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
}

export async function answer(id: string, prompt: Prompt, optionId = "", text = "") {
  state(id).error = "";
  await rpc.call("prompts.answer", { sessionId: id, promptId: prompt.id, optionId, text }).catch((e) => {
    state(id).error = e instanceof Error ? e.message : String(e);
  });
}

/** Picks option `index` of the menu on screen (verified before Enter). */
export async function pickMenu(id: string, index: number) {
  const p = state(id);
  if (!p.menu || p.busy) return;
  p.busy = true;
  p.error = "";
  try {
    const ok = await selectOption(id, p.menu, index);
    if (!ok) p.error = "The menu changed before it could be answered. Answer it in the terminal.";
  } finally {
    p.busy = false;
  }
}

export function dismiss(id: string) {
  const p = state(id);
  p.detected = false;
  p.menu = null;
  p.dismissedAt = Date.now();
  if (p.needsInput) void rpc.call("prompts.dismiss", { id }).catch(() => {});
}

// Folder trust: the project folder was picked in moa (Add, or No project),
// which is that decision made — a new session's "trust this
// folder?" is answered yes once, in its first 30 seconds. Never anything else:
// the question must mention trust and not the bypass-permissions warning.
const trustQuestion = /\btrust\b.*\?/i;
const trustYes = /^(yes|trust)\b/i;
function autoTrust(id: string, lines: string[], menu: Menu | null) {
  if (!menu || trustDone.has(id)) return;
  const s = tabs.sessions.find((x) => x.id === id);
  if (!s || Date.now() - Date.parse(s.createdAt) > 30_000) return;
  const text = lines.join("\n");
  if (!trustQuestion.test(menu.title) || /bypass/i.test(text)) return;
  const yes = menu.options.findIndex((o) => trustYes.test(o));
  if (yes < 0) return;
  trustDone.add(id);
  void pickMenu(id, yes);
}

// Screen detection runs for the active tab once output goes quiet. Only the
// bottom lines decide: menus and their key hints render there, while the
// agent's own answer text (which may mention "↑/↓" or "Enter") sits above.
const lastChecked = new Map<string, number>();
function detectTick() {
  const id = tabs.activeId;
  if (!id) return;
  const last = terminals.lastData(id);
  if (!last || Date.now() - last < 700 || lastChecked.get(id) === last) return;
  lastChecked.set(id, last);
  const p = state(id);
  p.detected = last > p.dismissedAt && looksLikePrompt(terminals.screenTail(id, 6));
  const lines = p.detected ? terminals.screenTail(id, 30) : [];
  p.menu = p.detected ? parseMenu(lines) : null;
  if (p.detected) autoTrust(id, lines, p.menu);
}

export function initPrompts() {
  rpc.on("prompts.update", apply);
  onSessionRemoved((id) => {
    watched.delete(id);
    lastChecked.delete(id);
    trustDone.delete(id);
    delete prompts[id];
  });
  onConnected(() => {
    const again = [...watched];
    watched.clear();
    for (const id of again) watchPrompts(id);
  });
  setInterval(detectTick, 400);
}
