// Recognises "the TUI is waiting for a choice" from the last screen lines.
// Used for agents/menus without structured data (agy, /model pickers, trust
// and safety dialogs). Only explicit menu markers count: a bare "❯" is also
// claude's normal input prompt, so it must not trigger on its own. Nor does
// "esc to cancel": it is agy's footer while it works, so it put a "waiting
// for you" card over a busy agy and locked the chat bar. Real dialogs carry
// one of these markers as well (claude: "Enter to confirm · Esc to cancel").
// Keep in step with core/providers/screen.go.

const markers: RegExp[] = [
  /↑\s*\/\s*↓/, // "↑/↓ Navigate"
  // Any "Enter to <verb>": claude's /model menu says "Enter to save".
  // "Return to" only with a TUI's verbs: "return to the previous step" is
  // plain English in an agent's answer.
  /\benter\s+to\s+[a-z]+/i,
  /\breturn\s+to\s+(confirm|select|continue|save|submit|send|accept|apply)\b/i,
  /\benter\s+confirm/i, // agy: "↑/↓ Navigate · enter Confirm"
  // Panels: claude's /usage, /status, /help ("←/→ to switch · Esc to close"),
  // /config ("↓ to navigate · ↑ to switch tabs · Esc to go back").
  /\besc\s+to\s+(close|go\s+back)\b/i,
  /←\s*\/\s*→\s+to\s+[a-z]+/i,
  /[↑↓]\s+to\s+(navigate|switch)\b/,
  /\(y\/n\)|\[y\/n\]/i,
  /trust this folder/i,
  /do you (trust|want to proceed|want to make this edit)/i,
  /^\s*[❯›>]\s*1\.\s+\S/m, // "❯ 1. Yes" — numbered menu with a cursor
];

export function looksLikePrompt(lines: string[]): boolean {
  const text = lines.join("\n");
  return markers.some((r) => r.test(text));
}

const rule = (l: string) => /^\s*─{20,}\s*$/.test(l);

/** Whether the bottom of the screen shows claude's input box: a "❯" line
 *  under a full-width rule, closed by another rule among the last lines.
 *  claude replaces the box with every menu, dialog and panel, so while it is
 *  there nothing is waiting, whatever the agent's own text above it says
 *  ("press Enter to …"). Keep in step with core/providers/claude/inputbox.go. */
export function inputBoxShown(screen: string[]): boolean {
  const lines = screen.map((l) => l.trimEnd()).filter((l) => l.trim() !== "");
  for (let j = lines.length - 1; j >= 0 && j >= lines.length - 8; j--) {
    if (!rule(lines[j])) continue;
    // The box's top is the nearest rule above its bottom one.
    for (let i = j - 1; i >= 0 && i >= j - 41; i--) {
      if (rule(lines[i])) return i + 1 < j && /^\s*[❯!]/.test(lines[i + 1]);
    }
    return false;
  }
  return false;
}
