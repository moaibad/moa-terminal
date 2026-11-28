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
export function addPending(id: string, text: string, files: number): string {
  if (!echoes(text, files)) return "";
  const c = state(id);
  const key = `pending-${++pendingSeq}`;
  c.pending.push({ key, text, files, at: Date.now(), users: userCount(c.messages) });
  return key;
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

export function initChat() {
  rpc.on("transcript.update", apply);
  onSessionRemoved((id) => {
    // Otherwise the daemon keeps watching a closed tab's transcript until
    // the connection drops. The session is usually gone already; that's fine.
    if (subscribed.delete(id)) void rpc.call("transcript.unsubscribe", { sessionId: id }).catch(() => {});
    delete chats[id];
  });
  onConnected(() => {
    // The daemon forgets subscriptions when the connection drops.
    const again = [...subscribed];
    subscribed.clear();
    for (const id of again) void subscribeChat(id);
  });
}
