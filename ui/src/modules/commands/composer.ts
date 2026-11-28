// The chat bar's "/" and "@" menus without the UI: which token the caret is
// in, how commands are ranked, and what picking an item does to the text.
import type { CommandOption } from "../../core/types";

export type TokenKind = "/" | "@";

// A token is text[start, end): "/model" or "@src/ma". query is what is typed
// between the trigger (and an opening quote) and the caret.
export interface Token { kind: TokenKind; start: number; end: number; query: string }

const space = /\s/;

// tokenAt finds the menu token around the caret: "/" only as the very first
// character of the message (agents read a command only there), "@" at the
// start or after whitespace. A token ends at whitespace; a quoted file
// (@"my file.txt") at its closing quote.
export function tokenAt(text: string, caret: number): Token | null {
  caret = Math.max(0, Math.min(caret, text.length));
  if (text.startsWith("/")) {
    let end = 1;
    while (end < text.length && !space.test(text[end])) end++;
    if (caret >= 1 && caret <= end) return { kind: "/", start: 0, end, query: text.slice(1, caret) };
  }
  const before = text.slice(0, caret);
  const quoted = /(?:^|\s)@"([^"\n]*)$/.exec(before);
  if (quoted) {
    const start = caret - quoted[1].length - 2;
    const close = text.indexOf('"', caret);
    const nl = text.indexOf("\n", caret);
    const end = close >= 0 && (nl < 0 || close < nl) ? close + 1 : caret;
    return { kind: "@", start, end, query: quoted[1] };
  }
  const plain = /(?:^|\s)@([^\s@"]*)$/.exec(before);
  if (plain) {
    const start = caret - plain[1].length - 1;
    let end = caret;
    while (end < text.length && !space.test(text[end])) end++;
    return { kind: "@", start, end, query: plain[1] };
  }
  return null;
}

// tokenKey names a token by where it starts, so a menu closed with Esc
// stays closed while the user keeps typing in it.
export function tokenKey(t: Token): string {
  return `${t.kind}${t.start}`;
}

// rankCommands keeps commands whose name starts with the query, then those
// that contain it, each group in the daemon's (alphabetical) order.
export function rankCommands(list: CommandOption[], query: string, max = 50): CommandOption[] {
  const q = query.toLowerCase();
  const prefix: CommandOption[] = [];
  const inner: CommandOption[] = [];
  for (const c of list) {
    const n = c.name.toLowerCase();
    if (n.startsWith(q)) prefix.push(c);
    else if (q && n.includes(q)) inner.push(c);
  }
  return [...prefix, ...inner].slice(0, max);
}

export function formatCommand(name: string): string {
  return "/" + name;
}

// formatFile is the mention for a path; one with spaces is quoted.
export function formatFile(path: string, dir = false): string {
  const p = dir && !path.endsWith("/") ? path + "/" : path;
  return /[\s"]/.test(p) ? `@"${p.replaceAll('"', "")}"` : "@" + p;
}

// applyInsert replaces the token with value and one space (reusing a space
// already there), and returns the caret position after it.
export function applyInsert(text: string, t: Token, value: string): { text: string; caret: number } {
  const head = text.slice(0, t.start) + value;
  const tail = text.slice(t.end);
  if (/^\s/.test(tail)) return { text: head + tail, caret: head.length + 1 };
  return { text: head + " " + tail, caret: head.length + 1 };
}
