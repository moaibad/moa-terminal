// Text handed back to a tab's chat bar from elsewhere (a sent message the
// agent never showed, picked for editing in the chat view). The chat bar
// takes it into its box when it is shown.
export const handedBack = $state<Record<string, string[]>>({});

export function handBack(id: string, text: string) {
  // Assigned, not pushed: `(x[id] ??= []).push()` would push into the plain
  // array, not the state proxy, and nothing would see it.
  handedBack[id] = [...(handedBack[id] ?? []), text];
}

export function takeHandedBack(id: string): string[] {
  const l = handedBack[id] ?? [];
  if (l.length) handedBack[id] = [];
  return [...l];
}

export function forgetHandedBack(id: string) {
  delete handedBack[id];
}
