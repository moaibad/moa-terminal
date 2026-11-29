// Applying a model or effort pick restarts the tab with it: a fresh session
// while there is no conversation yet, otherwise the same conversation
// resumed. Shared by the model and effort chips. An agent whose resumed
// conversation keeps its model (opencode) has a started conversation's
// model switched in place instead, in its own picker (session.switchModel).
import { rpc } from "../../core/rpc";
import type { Session } from "../../core/types";
import { chats } from "../chat/store.svelte";
import { relaunch } from "../tabs/store.svelte";
import { models, remember } from "./store.svelte";

export interface RestartState {
  started: boolean;
  blocked: string;
  /** Apply switches the model in the running session, without a restart. */
  inPlace: boolean;
}

/** Whether the tab has a conversation, and why it can't restart now ("" if
 *  it can). forModel: a model pick, which some agents switch in place.
 *  Reads reactive state, so call it from a $derived. */
export function restartState(session: Session, forModel = false): RestartState {
  const list = models.lists[session.profileId];
  const chat = chats[session.id];
  // A resumed or continued tab has a conversation even before its
  // transcript loads; treating it as empty would open a NEW session and
  // close the resumed one. A failed transcript also counts as started.
  const started = session.mode !== "new" || (chat?.messages.length ?? 0) > 0 || !!chat?.error;
  // A new tab with a transcript not loaded yet may still have a conversation
  // (e.g. after the window reopened), so wait rather than guess.
  const unknown = !started && !chat?.ready;
  const inPlace = forModel && started && !!list?.resumeKeepsModel && !!list?.switchesInPlace;
  const blocked =
    session.state !== "running"
      ? "The session has ended."
      : unknown
        ? "Loading the conversation. Try again in a moment."
        : chat?.busy
          ? "The agent is working. Pick again once it is done."
          : inPlace
            ? ""
            : started && list?.resumeKeepsModel
            ? "This agent keeps a conversation's model on restart. Switch it with /models in the terminal."
            : started && !session.agentSessionId
              ? "This conversation can't be resumed yet. Try again in a moment."
              : "";
  return { started, blocked, inPlace };
}

/** The footer note under a picker. */
export function restartNote(r: RestartState): string {
  if (r.blocked) return r.blocked;
  if (r.inPlace) return "Switches the model in this session.";
  return (r.started ? "Restarts this tab and resumes this conversation." : "Restarts this tab (no conversation yet).");
}

/** Restarts the tab with a new model/effort and remembers it for the
 *  profile's next sessions. */
export function applyPick(session: Session, started: boolean, model: string, effort: string) {
  const c = { model, effort };
  remember(session.profileId, c);
  void relaunch(session, c, started);
}

/** Switches a running session's model in place and remembers it for the
 *  profile's next sessions. */
export async function switchInPlace(session: Session, model: string, effort: string) {
  await rpc.call("session.switchModel", { id: session.id, model });
  remember(session.profileId, { model, effort });
}
