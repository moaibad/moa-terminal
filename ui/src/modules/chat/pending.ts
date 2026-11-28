// Messages the user sent that the agent's transcript doesn't show yet. agy's
// chat only reloads once its output settles (often when the turn is over),
// so without these the user's own message appeared seconds or minutes late.
import type { Message } from "../../core/types";

export interface Pending {
  key: string;
  text: string; // what the user typed (without attachment paths)
  files: number; // attachments sent with it
  at: number; // ms, of the last send (a retry restarts the Retry clock)
  since: number; // ms, of the first send: copies stamped from then on count
  // User messages in the transcript when it was sent, for transcripts
  // without times (agy); -1 when the chat had no snapshot yet.
  users: number;
  payload: string; // exactly what was typed into the agent (attachments as paths)
  retrying?: boolean;
  error?: string; // why the last retry failed, or that it may have arrived
}

/** A message the transcript still doesn't show this long after it was sent,
 *  while the agent is idle, likely never reached the agent (an Enter lost in
 *  a TUI redraw, a menu that took it): it offers Retry and Edit. Not while
 *  the agent works: agy's chat only catches up when its turn ends. */
export const UNSEEN_MS = 45_000;

export function unseen(p: Pending, busy: boolean, now: number): boolean {
  return !busy && !p.retrying && now - p.at >= UNSEEN_MS;
}

// Compared loosely: agents rewrite a message a little (claude turns an image
// path into "[Image #1]", whitespace and line breaks change).
export function normalize(s: string): string {
  return s
    .replace(/\[Image #\d+\]/gi, " ")
    .replace(/\s+/g, " ")
    .trim()
    .toLowerCase();
}

// A "!cmd" typed in the chat bar comes back as a shell block holding "cmd".
function userText(m: Message): string {
  const part = (b: Message["blocks"][number]) => (b.kind === "text" ? (b.text ?? "") : b.kind === "shell" && b.text ? `!${b.text}` : "");
  return normalize(m.blocks.map(part).join(" "));
}

function carries(p: Pending, m: Message): boolean {
  const want = normalize(p.text).slice(0, 80);
  return !want || userText(m).includes(want);
}

export function userCount(messages: Message[]): number {
  return messages.filter((m) => m.role === "user").length;
}

/** How much earlier than the send a transcript copy may be stamped: agents
 *  record the time themselves, opencode only in whole seconds. */
export const CLOCK_SKEW_MS = 2000;

// A copy stamped with a time counts from the first send on: a count taken at
// send time breaks when the conversation is replaced (claude's /clear starts
// a smaller transcript) or wasn't loaded yet. Without times the count is all
// there is.
function fresh(p: Pending, m: Message, index: number): boolean {
  const t = Date.parse(m.time ?? "");
  if (Number.isFinite(t)) return t >= p.since - CLOCK_SKEW_MS;
  return p.users >= 0 && index >= p.users;
}

/** Whether the transcript now holds the pending message: a user message
 *  sent since (by its time, else newer than the ones there when it was
 *  sent), containing its text. */
export function delivered(p: Pending, messages: Message[]): boolean {
  let i = -1;
  for (const m of messages) {
    if (m.role !== "user") continue;
    i++;
    if (fresh(p, m, i) && carries(p, m)) return true;
  }
  return false;
}

/** Re-anchors the count baseline of a bubble when the transcript it was
 *  counted against changed under it. `snapshot` is a full, loaded one
 *  (reset and ready); `first` is the chat's first loaded update. */
export function rebase(p: Pending, messages: Message[], snapshot: boolean, first: boolean, replaced = false) {
  const n = userCount(messages);
  if (p.users < 0 && first) {
    // Sent before the chat was loaded: the bubble is the newest thing sent,
    // so only the last user message can be its copy.
    const users = messages.filter((m) => m.role === "user");
    p.users = n > 0 && carries(p, users[n - 1]) ? n - 1 : n;
  } else if (snapshot && (p.users > n || replaced)) {
    // replaced: agy's new conversation after /clear may hold as many user
    // messages as the old one did.
    // A smaller conversation replaced the one counted (/clear): all of it
    // came after the old baseline.
    p.users = 0;
  }
}

/** Whether a message should be echoed at all: slash commands are handled by
 *  the agent's TUI and usually never become a user message. */
export function echoes(text: string, files: number): boolean {
  const t = text.trim();
  return files > 0 || (t !== "" && !t.startsWith("/"));
}

/** How long an echo may wait for its transcript copy before it goes away
 *  (the message was sent either way; this only bounds a stale bubble). */
export const PENDING_MAX_MS = 10 * 60 * 1000;

/** The pending bubble as a transcript message. */
export function asMessage(p: Pending): Message {
  const note = p.files ? `📎 ${p.files} attachment${p.files > 1 ? "s" : ""}` : "";
  const text = [p.text.trim(), note].filter(Boolean).join("\n\n");
  return { id: p.key, role: "user", time: new Date(p.at).toISOString(), blocks: [{ kind: "text", text }] };
}

/** When a chat whose sent message still shows as pending resubscribes (see
 *  heal in the store): once the oldest has waited the first step, then
 *  after each further gap, then never again until no bubble is left. Each
 *  resubscribe makes the daemon load afresh (for agy a new `agy acp`). */
export const HEAL_STEPS_MS = [12_000, 30_000, 60_000];

export interface HealTrack { count: number; last: number }

export function healDue(t: HealTrack | undefined, oldestAt: number, busy: boolean, now: number): boolean {
  const n = t?.count ?? 0;
  // A working agent's chat lags on purpose (agy reloads when output settles).
  if (busy || n >= HEAL_STEPS_MS.length || now - oldestAt <= HEAL_STEPS_MS[0]) return false;
  return !t || now - t.last >= HEAL_STEPS_MS[n];
}

/** Why a failed send may still have reached the agent, or "" when it was
 *  refused. The connection dropping or the reply not coming in time says
 *  nothing about whether the daemon typed it; an error the daemon returned
 *  means it did not (rpc.ts words these two). */
export function mayHaveArrived(err: string): string {
  if (err === "daemon connection lost") return "The connection to the daemon dropped while this was being sent: it may have arrived. Check the terminal before sending it again.";
  if (err.startsWith("no answer from the daemon (")) return "The daemon didn't confirm this message in time: it may still have arrived. Check the terminal before sending it again.";
  return "";
}

export function errorText(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}
