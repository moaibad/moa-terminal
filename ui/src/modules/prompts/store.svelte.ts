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
  manual: boolean; // user opened the key strip
  dismissedAt: number; // ignore detection until new output after this
  error: string;
}

export const prompts = $state<Record<string, PromptState>>({});
const watched = new Set<string>();

function state(id: string): PromptState {
  if (!prompts[id]) prompts[id] = { structured: [], needsInput: false, detected: false, manual: false, dismissedAt: 0, error: "" };
  return prompts[id];
}

/** What the strip above the chat bar shows, if anything. */
export function popupKind(id: string): "structured" | "keys" | null {
  const p = prompts[id];
  if (!p) return null;
  if (p.structured.length) return "structured";
  if (p.needsInput || p.detected || p.manual) return "keys";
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

function fail(id: string, e: unknown) {
  state(id).error = e instanceof Error ? e.message : String(e);
}

export async function answer(id: string, prompt: Prompt, optionId = "", text = "") {
  state(id).error = "";
  await rpc.call("prompts.answer", { sessionId: id, promptId: prompt.id, optionId, text }).catch((e) => fail(id, e));
}

export async function sendKeys(id: string, keys: string[]) {
  await rpc.call("input.keys", { sessionId: id, keys }).catch((e) => fail(id, e));
}

export function toggleKeys(id: string) {
  const p = state(id);
  p.manual = !p.manual;
}

export function dismiss(id: string) {
  const p = state(id);
  p.manual = false;
  p.detected = false;
  p.dismissedAt = Date.now();
  if (p.needsInput) void rpc.call("prompts.dismiss", { id }).catch(() => {});
}

// Screen detection runs for the active tab once output goes quiet. Only the
// bottom lines count: menus and their key hints render there, while the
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
