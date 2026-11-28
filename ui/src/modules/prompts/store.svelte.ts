import { rpc } from "../../core/rpc";
import type { Prompt, PromptsUpdate } from "../../core/types";
import { onConnected } from "../connection/store.svelte";
import { onSessionRemoved, tabs } from "../tabs/store.svelte";
import { terminals } from "../terminal/terminal";
import { looksLikePrompt } from "./detect";

export interface PromptState {
  structured: Prompt[];
  needsInput: boolean; // from hooks (claude Notification)
  detected: boolean; // from screen detection
  manual: boolean; // user opened the keyboard popup
  screen: string[];
  dismissedAt: number; // ignore detection until new output after this
  error: string;
}

export const prompts = $state<Record<string, PromptState>>({});
const watched = new Set<string>();

function state(id: string): PromptState {
  if (!prompts[id]) prompts[id] = { structured: [], needsInput: false, detected: false, manual: false, screen: [], dismissedAt: 0, error: "" };
  return prompts[id];
}

/** The popup is open when there is something to answer or the user asked. */
export function popupKind(id: string): "structured" | "generic" | null {
  const p = prompts[id];
  if (!p) return null;
  if (p.structured.length) return "structured";
  if (p.needsInput || p.detected || p.manual) return "generic";
  return null;
}

/** Chat input must wait while the agent shows a menu: Enter would pick an
 *  option (e.g. accept a trust dialog) instead of sending a message. */
export function blocksChat(id: string): boolean {
  const p = prompts[id];
  return !!p && (p.structured.length > 0 || p.needsInput || p.detected);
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
  if (p.needsInput || p.structured.length) p.screen = terminals.screenTail(u.sessionId);
}

export async function answer(id: string, prompt: Prompt, optionId = "", text = "") {
  const p = state(id);
  p.error = "";
  try {
    await rpc.call("prompts.answer", { sessionId: id, promptId: prompt.id, optionId, text });
  } catch (e) {
    p.error = e instanceof Error ? e.message : String(e);
  }
}

export async function sendKeys(id: string, keys: string[]) {
  await rpc.call("input.keys", { sessionId: id, keys }).catch((e) => (state(id).error = String(e.message ?? e)));
}

export async function sendText(id: string, text: string) {
  await rpc.call("input.text", { sessionId: id, text }).catch((e) => (state(id).error = String(e.message ?? e)));
}

export function openManual(id: string) {
  const p = state(id);
  p.manual = true;
  p.screen = terminals.screenTail(id);
}

export function dismiss(id: string) {
  const p = state(id);
  p.manual = false;
  p.detected = false;
  p.dismissedAt = Date.now();
  if (p.needsInput) void rpc.call("prompts.dismiss", { id }).catch(() => {});
}

// Screen detection runs for the active tab only, once output goes quiet.
let lastChecked = new Map<string, number>();
function detectTick() {
  const id = tabs.activeId;
  if (!id) return;
  const last = terminals.lastData(id);
  if (!last || Date.now() - last < 700 || lastChecked.get(id) === last) return;
  lastChecked.set(id, last);
  const p = state(id);
  const lines = terminals.screenTail(id);
  const hit = last > p.dismissedAt && looksLikePrompt(lines);
  p.detected = hit;
  if (hit || p.manual || p.needsInput) p.screen = lines;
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

/** Refresh the screen snippet while the generic popup is open. */
export function refreshScreen(id: string) {
  const p = prompts[id];
  if (p) p.screen = terminals.screenTail(id);
}
