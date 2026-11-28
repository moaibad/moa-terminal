// Messages the user sent that the agent's transcript doesn't show yet. agy's
// chat only reloads once its output settles (often when the turn is over),
// so without these the user's own message appeared seconds or minutes late.
import type { Message } from "../../core/types";

export interface Pending {
  key: string;
  text: string; // what the user typed (without attachment paths)
  files: number; // attachments sent with it
  at: number; // ms
  users: number; // user messages in the transcript when it was sent
  payload: string; // exactly what was typed into the agent (attachments as paths)
  retrying?: boolean;
  error?: string; // why the last retry failed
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

function userTexts(messages: Message[]): string[] {
  return messages
    .filter((m) => m.role === "user")
    .map((m) => normalize(m.blocks.map((b) => (b.kind === "text" ? (b.text ?? "") : "")).join(" ")));
}

export function userCount(messages: Message[]): number {
  return messages.filter((m) => m.role === "user").length;
}

/** Whether the transcript now holds the pending message: a user message
 *  newer than the ones there when it was sent, containing its text. */
export function delivered(p: Pending, messages: Message[]): boolean {
  const fresh = userTexts(messages).slice(p.users);
  if (!fresh.length) return false;
  const want = normalize(p.text).slice(0, 80);
  return !want || fresh.some((t) => t.includes(want));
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
