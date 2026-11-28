// How a message from the chat bar reaches the agent, apart from the UI: it
// lives outside the bar so a message still going out when the bar goes away
// (the tab switched to Terminal, another tab shown) is neither lost nor sent
// out of order by a fresh bar.
import type { Prompt } from "../../core/types";

export interface Outgoing {
  q?: Prompt; // a question card being answered with typed text
  text: string; // what the user typed
  payload: string; // what is typed into the agent (attachments as paths)
  echo: string; // its pending bubble, "" when none
}

/** The effects of sending, per session (see outbox.svelte.ts). */
export interface Courier {
  answer(q: Prompt, text: string): Promise<boolean>;
  /** Why typing must wait (a menu on screen), or "". */
  screenBlocks(): Promise<string>;
  type(payload: string): Promise<unknown>;
  dropEcho(echo: string): void;
  /** Why a failed send may still have arrived, or "" for a refusal
   *  (mayHaveArrived in chat/pending.ts). */
  unsureWhy(err: string): string;
  /** Keeps the bubble, saying it may have arrived. */
  unsure(echo: string, why: string): void;
  /** Puts the text back into the chat bar, with an error for it. */
  giveBack(text: string, error: string): void;
}

export async function deliver(m: Outgoing, d: Courier): Promise<void> {
  if (m.q) {
    // The daemon answers structured prompts itself (it knows the menu the
    // TUI shows for them), so no screen check here. The card shows why.
    if (!(await d.answer(m.q, m.text).catch(() => false))) d.giveBack(m.text, "");
    return;
  }
  // Detection lags behind output: re-read the screen right before sending,
  // since Enter on a menu would accept its default.
  let why: string;
  try {
    why = await d.screenBlocks();
  } catch (e) {
    why = errorText(e);
  }
  if (why) {
    d.dropEcho(m.echo);
    d.giveBack(m.payload, why);
    return;
  }
  try {
    await d.type(m.payload);
  } catch (e) {
    const err = errorText(e);
    const unsure = d.unsureWhy(err);
    // Giving it back invites sending it twice when it did arrive. A message
    // without a bubble (a slash command) has nowhere else to show, so it
    // comes back with the warning.
    if (unsure && m.echo) d.unsure(m.echo, unsure);
    else {
      d.dropEcho(m.echo);
      d.giveBack(m.payload, unsure || err);
    }
  }
}

/** One queue per session: messages go out one at a time, in order. */
export class Lanes {
  private tails = new Map<string, Promise<void>>();

  run(id: string, job: () => Promise<void>): Promise<void> {
    const next = (this.tails.get(id) ?? Promise.resolve()).then(job).catch(() => {});
    this.tails.set(id, next);
    void next.then(() => {
      if (this.tails.get(id) === next) this.tails.delete(id);
    });
    return next;
  }

  forget(id: string) {
    this.tails.delete(id);
  }
}

function errorText(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}
