import { rpc } from "../../core/rpc";
import type { Message, TranscriptUpdate } from "../../core/types";
import { onConnected } from "../connection/store.svelte";
import { onSessionRemoved } from "../tabs/store.svelte";

export interface ChatState { messages: Message[]; ready: boolean; busy: boolean; error: string }

export const chats = $state<Record<string, ChatState>>({});
const subscribed = new Set<string>();

function state(id: string): ChatState {
  if (!chats[id]) chats[id] = { messages: [], ready: false, busy: false, error: "" };
  return chats[id];
}

function apply(u: TranscriptUpdate) {
  const c = state(u.sessionId);
  c.ready = u.ready;
  c.busy = u.busy;
  if (u.reset) {
    c.messages = u.upserts;
    return;
  }
  for (const m of u.upserts) {
    const i = c.messages.findIndex((x) => x.id === m.id);
    if (i >= 0) c.messages[i] = m;
    else c.messages.push(m);
  }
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
    subscribed.delete(id);
    delete chats[id];
  });
  onConnected(() => {
    // The daemon forgets subscriptions when the connection drops.
    const again = [...subscribed];
    subscribed.clear();
    for (const id of again) void subscribeChat(id);
  });
}
