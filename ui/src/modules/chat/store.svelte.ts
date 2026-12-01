import { rpc } from "../../core/rpc";
import type { Message, TranscriptUpdate } from "../../core/types";
import { onConnected } from "../connection/store.svelte";
import { onSessionRemoved } from "../tabs/store.svelte";
import { delivered, echoes, errorText, healDue, mayHaveArrived, PENDING_MAX_MS, rebase, userCount, type HealTrack, type Pending } from "./pending";

// loaded: a ready update has arrived (until then the messages are not the
// conversation yet, so a send can't be counted against them).
// open: what the reader folded open, by row key. It belongs to the session
// and not to the row's component, which Svelte may build again whenever the
// conversation changes — a tool call opened used to close itself when the
// next turn arrived.
export interface ChatState { messages: Message[]; ready: boolean; busy: boolean; error: string; pending: Pending[]; loaded: boolean; open: Record<string, boolean> }

export const chats = $state<Record<string, ChatState>>({});
const subscribed = new Set<string>();

function state(id: string): ChatState {
  if (!chats[id]) chats[id] = { messages: [], ready: false, busy: false, error: "", pending: [], loaded: false, open: {} };
  return chats[id];
}

/** Whether a row is folded open, `fallback` deciding for one the reader
 *  hasn't touched (a running turn's work shows itself). */
export function rowOpen(id: string, key: string, fallback: boolean): boolean {
  return chats[id]?.open[key] ?? fallback;
}

/** Folds a row open or shut, from whatever it shows now. */
export function toggleRow(id: string, key: string, shown: boolean) {
  state(id).open[key] = !shown;
}

function apply(u: TranscriptUpdate) {
  // A late update for a closed tab must not bring its state back.
  if (!subscribed.has(u.sessionId)) return;
  const c = state(u.sessionId);
  c.ready = u.ready;
  c.busy = u.busy;
  // A loaded snapshot sharing no message with the chat shown is another
  // conversation (/clear, or the tab moved to the one agy/opencode started).
  let replaced = false;
  if (u.reset) {
    if (u.ready && c.loaded && c.messages.length) {
      const old = new Set(c.messages.map((m) => m.id));
      replaced = !u.upserts.some((m) => old.has(m.id));
    }
    c.messages = u.upserts;
  } else {
    for (const m of u.upserts) {
      const i = c.messages.findIndex((x) => x.id === m.id);
      if (i >= 0) c.messages[i] = m;
      else c.messages.push(m);
    }
  }
  const first = u.ready && !c.loaded;
  if (u.ready) c.loaded = true;
  // A not-ready reset (a daemon that just restarted) is empty for now, not
  // a new conversation.
  for (const p of c.pending) rebase(p, c.messages, u.reset && u.ready, first, replaced);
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
  const now = Date.now();
  c.pending.push({ key, text, files, at: now, since: now, users: c.loaded ? userCount(c.messages) : -1, payload });
  return key;
}

/** Types a pending message into the agent again. It keeps the first send's
 *  time and count, so whichever copy the transcript shows first clears it;
 *  the daemon refuses while a menu is open. */
export async function retryPending(id: string, key: string) {
  const p = chats[id]?.pending.find((x) => x.key === key);
  if (!p || p.retrying) return;
  p.retrying = true;
  p.error = "";
  try {
    await rpc.call("input.text", { sessionId: id, text: p.payload }, 25_000);
    p.at = Date.now();
  } catch (e) {
    const err = errorText(e);
    p.error = mayHaveArrived(err) || err;
  } finally {
    p.retrying = false;
  }
}

export function dropPending(id: string, key: string) {
  const c = chats[id];
  if (c && key) c.pending = c.pending.filter((p) => p.key !== key);
}

/** Keeps a bubble whose send failed in a way that says nothing about
 *  whether the agent got it, with why (offering Retry and Edit). */
export function markUnsure(id: string, key: string, why: string) {
  const p = chats[id]?.pending.find((x) => x.key === key);
  if (p) p.error = why;
}

/** Start receiving a session's conversation (kept until the tab closes). */
export async function subscribeChat(id: string) {
  if (subscribed.has(id)) return;
  subscribed.add(id);
  try {
    await rpc.call("transcript.subscribe", { sessionId: id });
  } catch (e) {
    // Not subscribed any more: the tab was closed meanwhile (after a daemon
    // restart, its session is gone), and its state must not come back.
    if (!subscribed.delete(id)) return;
    state(id).error = errorText(e);
  }
}

// A sent message still shown as pending after a while means this chat may
// have missed updates (seen after a daemon restart: the daemon had the reply,
// the window never got it). Subscribing again makes the daemon load afresh
// and send a full snapshot, so it backs off and gives up (see healDue).
const heals = new Map<string, HealTrack>();

function heal() {
  const now = Date.now();
  for (const id of subscribed) {
    const c = chats[id];
    if (!c?.pending.length) {
      heals.delete(id);
      continue;
    }
    const t = heals.get(id);
    if (!healDue(t, Math.min(...c.pending.map((p) => p.at)), c.busy, now)) continue;
    heals.set(id, { count: (t?.count ?? 0) + 1, last: now });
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
    heals.delete(id);
  });
  onConnected(() => {
    // The daemon forgets subscriptions when the connection drops.
    const again = [...subscribed];
    subscribed.clear();
    for (const id of again) void subscribeChat(id);
  });
}
