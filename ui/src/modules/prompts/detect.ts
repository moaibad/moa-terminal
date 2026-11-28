// Recognises "the TUI is waiting for a choice" from the last screen lines.
// Used for agents/menus without structured data (agy, /model pickers, trust
// and safety dialogs). Only explicit menu markers count: a bare "❯" is also
// claude's normal input prompt, so it must not trigger on its own.

const markers: RegExp[] = [
  /↑\s*\/\s*↓/, // "↑/↓ Navigate"
  /\b(enter|return)\s+to\s+(confirm|select|continue)/i,
  /\besc\s+to\s+(cancel|exit|go back)/i,
  /\(y\/n\)|\[y\/n\]/i,
  /do you (trust|want to proceed|want to make this edit)/i,
  /^\s*[❯›>]\s*1\.\s+\S/m, // "❯ 1. Yes" — numbered menu with a cursor
];

export function looksLikePrompt(lines: string[]): boolean {
  const text = lines.join("\n");
  return markers.some((r) => r.test(text));
}
