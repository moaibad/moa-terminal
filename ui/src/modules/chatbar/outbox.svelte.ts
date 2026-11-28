// Per-session sending for the chat bar. The bar exists only while its tab
// shows Chat, but a message may take up to ~20 s to go out (or be refused):
// the queue, the delivery and what comes back of it live here, and the bar
// picks the text (handback) and the error up whenever it is shown again.
import { rpc } from "../../core/rpc";
import type { Prompt } from "../../core/types";
import { withAttachments } from "../attachments/attach";
import { mayHaveArrived } from "../chat/pending";
import { addPending, dropPending, markUnsure } from "../chat/store.svelte";
import { answer, screenBlocks } from "../prompts/store.svelte";
import { deliver, Lanes, type Courier } from "./delivery";
import { returnUnsent } from "./handback.svelte";

/** The chat bar's error line, per session. */
export const sendErrors = $state<Record<string, string>>({});

const lanes = new Lanes();
// Closed tabs: a delivery finishing late must not bring their state back.
const closed = new Set<string>();

export function setSendError(id: string, error: string) {
  if (closed.has(id)) return;
  if (error) sendErrors[id] = error;
  else delete sendErrors[id];
}

/** Queues a message the bar has already cleared from its box. `files` are
 *  the stored attachment paths (none for a question's typed answer). */
export function post(id: string, text: string, files: string[], q?: Prompt) {
  const payload = q ? text : withAttachments(text, files);
  // Shown at once: agy's chat may only catch up when its turn is over.
  const echo = q ? "" : addPending(id, text, files.length, payload);
  void lanes.run(id, () => deliver({ q, text, payload, echo }, courier(id)));
}

function courier(id: string): Courier {
  return {
    answer: (q, t) => answer(id, q, "", t),
    screenBlocks: () => screenBlocks(id),
    // The daemon gives up after ~20 s at most (waiting for an earlier
    // message, then typing); never wait longer than that here.
    type: (payload) => rpc.call("input.text", { sessionId: id, text: payload }, 25_000),
    dropEcho: (echo) => dropPending(id, echo),
    unsureWhy: mayHaveArrived,
    unsure: (echo, why) => markUnsure(id, echo, why),
    giveBack: (text, error) => {
      if (closed.has(id)) return;
      returnUnsent(id, text);
      if (error) setSendError(id, error);
    },
  };
}

export function forgetOutbox(id: string) {
  closed.add(id);
  lanes.forget(id);
  delete sendErrors[id];
}
