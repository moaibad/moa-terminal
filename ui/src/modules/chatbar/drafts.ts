// The chat bar is re-created per tab, so what was typed (and the messages
// sent, for ArrowUp recall) is kept here per session until its tab closes.
import { onSessionRemoved } from "../tabs/store.svelte";
import { forgetHandedBack } from "./handback.svelte";
import { forgetOutbox } from "./outbox.svelte";

export interface Draft { text: string; sent: string[] }

const drafts = new Map<string, Draft>();

export function draftFor(id: string): Draft {
  let d = drafts.get(id);
  if (!d) drafts.set(id, (d = { text: "", sent: [] }));
  return d;
}

export function initDrafts() {
  onSessionRemoved((id) => {
    drafts.delete(id);
    forgetHandedBack(id);
    forgetOutbox(id);
  });
}
