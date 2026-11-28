// Text handed back to a tab's chat bar from elsewhere: a sent message the
// agent never showed, picked for editing in the chat view, or a message the
// daemon refused. The chat bar takes it into its box when it is shown, so
// nothing is lost while the bar isn't there (Terminal view, another tab).
export interface HandedBack {
  text: string;
  focus: boolean; // the user asked for it (Edit), so the box takes focus
}

export const handedBack = $state<Record<string, HandedBack[]>>({});

function push(id: string, b: HandedBack) {
  // Assigned, not pushed: `(x[id] ??= []).push()` would push into the plain
  // array, not the state proxy, and nothing would see it.
  handedBack[id] = [...(handedBack[id] ?? []), b];
}

/** A message picked for editing. */
export function handBack(id: string, text: string) {
  push(id, { text, focus: true });
}

/** A message that didn't go out: back into the box, without taking focus. */
export function returnUnsent(id: string, text: string) {
  push(id, { text, focus: false });
}

export function takeHandedBack(id: string): HandedBack[] {
  const l = handedBack[id] ?? [];
  if (l.length) handedBack[id] = [];
  return [...l];
}

export function forgetHandedBack(id: string) {
  delete handedBack[id];
}
