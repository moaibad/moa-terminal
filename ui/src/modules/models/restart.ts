// Applying a model or effort pick restarts the tab with it: a fresh session
// while there is no conversation yet, otherwise the same conversation
// resumed. Shared by the model and effort chips.
import type { Session } from "../../core/types";
import { chats } from "../chat/store.svelte";
import { relaunch } from "../tabs/store.svelte";
import { models, remember } from "./store.svelte";

/** Whether the tab has a conversation, and why it can't restart now ("" if
 *  it can). Reads reactive state, so call it from a $derived. */
export function restartState(session: Session): { started: boolean; blocked: string } {
  const list = models.lists[session.profileId];
  const chat = chats[session.id];
  // A resumed or continued tab has a conversation even before its
  // transcript loads; treating it as empty would open a NEW session and
  // close the resumed one. A failed transcript also counts as started.
  const started = session.mode !== "new" || (chat?.messages.length ?? 0) > 0 || !!chat?.error;
  // A new tab with a transcript not loaded yet may still have a conversation
  // (e.g. after the window reopened), so wait rather than guess.
  const unknown = !started && !chat?.ready;
  const blocked =
    session.state !== "running"
      ? "The session has ended."
      : unknown
        ? "Loading the conversation. Try again in a moment."
        : chat?.busy
          ? "The agent is working. Pick again once it is done."
          : started && list?.resumeKeepsModel
            ? "This agent keeps a conversation's model on restart. Switch it with /models in the terminal."
            : started && !session.agentSessionId
              ? "This conversation can't be resumed yet. Try again in a moment."
              : "";
  return { started, blocked };
}

/** The footer note under a picker. */
export function restartNote(r: { started: boolean; blocked: string }): string {
  return r.blocked || (r.started ? "Restarts this tab and resumes this conversation." : "Restarts this tab (no conversation yet).");
}

/** Restarts the tab with a new model/effort and remembers it for the
 *  profile's next sessions. */
export function applyPick(session: Session, started: boolean, model: string, effort: string) {
  const c = { model, effort };
  remember(session.profileId, c);
  void relaunch(session, c, started);
}
