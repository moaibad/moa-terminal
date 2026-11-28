import { rpc } from "../../core/rpc";
import type { Message, TranscriptUpdate } from "../../core/types";
import { onConnected } from "../connection/store.svelte";
import { onSessionRemoved } from "../tabs/store.svelte";
import { delivered, echoes, PENDING_MAX_MS, userCount, type Pending } from "./pending";

export interface ChatState { messages: Message[]; ready: boolean; busy: boolean; error: string; pending: Pending[] }

export const chats = $state<Record<string, ChatState>>({});
const subscribed = new Set<string>();

function state(id: string): ChatState {
  if (!chats[id]) chats[id] = { messages: [], ready: false, busy: false, error: "", pending: [] };
  return chats[id];
}

function apply(u: TranscriptUpdate) {
  // A late update for a closed tab must not bring its state back.
  if (!subscribed.has(u.sessionId)) return;
  const c = state(u.sessionId);
  c.ready = u.ready;
  c.busy = u.busy;
  if (u.reset) {
    c.messages = u.upserts;
  } else {
    for (const m of u.upserts) {
      const i = c.messages.findIndex((x) => x.id === m.id);
      if (i >= 0) c.messages[i] = m;
      else c.messages.push(m);
    }
  }
  prunePending(c);
}

function prunePending(c: ChatState) {
  if (!c.pending.length) return;
  const now = Date.now();
  const left = c.pending.filter((p) => now - p.at < PENDING_MAX_MS && !delivered(p, c.messages));
  if (left.length !== c.pending.length) c.pending = left;
}

let pendingSeq = 0;

/** Shows a sent message right away, until the transcript has it. Returns
 *  its key (to drop it if sending fails), or "" when nothing is echoed. */
export function addPending(id: string, text: string, files: number, payload = text): string {
  if (!echoes(text, files)) return "";
  const c = state(id);
  const key = `pending-${++pendingSeq}`;
  c.pending.push({ key, text, files, at: Date.now(), users: userCount(c.messages), payload });
  return key;
}

/** Types a pending message into the agent again. It keeps the count of user
 *  messages from the first send, so whichever copy the transcript shows
 *  first clears it; the daemon refuses while a menu is open. */
export async function retryPending(id: string, key: string) {
  const p = chats[id]?.pending.find((x) => x.key === key);
  if (!p || p.retrying) return;
  p.retrying = true;
  p.error = "";
  try {
    await rpc.call("input.text", { sessionId: id, text: p.payload }, 25_000);
    p.at = Date.now();
  } catch (e) {
    p.error = e instanceof Error ? e.message : String(e);
  } finally {
    p.retrying = false;
  }
}

export function dropPending(id: string, key: string) {
  const c = chats[id];
  if (c && key) c.pending = c.pending.filter((p) => p.key !== key);
}

/** Start receiving a session's conversation (kept until the tab closes). */
export async function subscribeChat(id: string) {
  if (subscribed.has(id)) return;
  subscribed.add(id);
  try {
    await rpc.call("transcript.subscribe", { sessionId: id });
  } catch (e) {
    subscribed.delete(id);
    state(id).error = e instanceof Error ? e.message : String(e);
  }
}

// A sent message still shown as pending after a while means this chat may
// have missed updates (seen after a daemon restart: the daemon had the reply,
// the window never got it). Subscribing again makes the daemon load afresh
// and send a full snapshot.
const PENDING_STALE_MS = 12_000;
const lastHeal = new Map<string, number>();

function heal() {
  const now = Date.now();
  for (const id of subscribed) {
    const c = chats[id];
    if (!c || !c.pending.some((p) => now - p.at > PENDING_STALE_MS)) continue;
    if (now - (lastHeal.get(id) ?? 0) < PENDING_STALE_MS) continue;
    lastHeal.set(id, now);
    void rpc.call("transcript.subscribe", { sessionId: id }).catch(() => {});
  }
}

export function initChat() {
  rpc.on("transcript.update", apply);
  setInterval(heal, 4000);
  onSessionRemoved((id) => {
    // Otherwise the daemon keeps watching a closed tab's transcript until
    // the connection drops. The session is usually gone already; that's fine.
    if (subscribed.delete(id)) void rpc.call("transcript.unsubscribe", { sessionId: id }).catch(() => {});
    delete chats[id];
    lastHeal.delete(id);
  });
  onConnected(() => {
    // The daemon forgets subscriptions when the connection drops.
    const again = [...subscribed];
    subscribed.clear();
    for (const id of again) void subscribeChat(id);
  });
}
