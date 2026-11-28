// Pure parsing of a TUI selection menu from screen lines (no dependencies,
// so it can be tested on its own).

export interface Menu {
  title: string; // the question above the options, when found
  options: string[];
  cursor: number; // index of the selected option
}

const marker = /^([❯›>▶])\s+(?=\S)/;
const boxEdges = /^[\s│|]+|[\s│|]+$/g;

function clean(line: string): string {
  // Keep indentation (it tells options apart from their descriptions) but
  // drop box-drawing borders some TUIs put around dialogs.
  const left = line.match(/^[│|]\s?/)?.[0].length ?? 0;
  return line.slice(left).replace(/[\s│|]+$/, "");
}

function indentOf(line: string): number {
  return line.length - line.trimStart().length;
}

function label(text: string): string {
  return text.replace(/^\d+\.\s+/, "").trim();
}

/** Finds the menu whose cursor is lowest on screen, or null. */
export function parseMenu(raw: string[]): Menu | null {
  const lines = raw.map(clean);
  let c = -1;
  for (let i = lines.length - 1; i >= 0; i--) {
    if (marker.test(lines[i].trimStart())) {
      c = i;
      break;
    }
  }
  if (c < 0) return null;
  const cur = lines[c];
  const markLen = cur.trimStart().match(marker)![0].length;
  const col = indentOf(cur) + markLen; // where option text starts

  // An option line starts its text at `col`; deeper lines are its description.
  const isOption = (l: string) => l.trim() !== "" && indentOf(l) === col && !marker.test(l.trimStart());
  const isDetail = (l: string) => l.trim() !== "" && indentOf(l) > col;

  const above: string[] = [];
  let i = c - 1;
  for (; i >= 0; i--) {
    if (isOption(lines[i])) above.unshift(lines[i].trim());
    else if (!isDetail(lines[i])) break;
  }
  const top = i;
  const below: string[] = [];
  for (let j = c + 1; j < lines.length; j++) {
    if (isOption(lines[j])) below.push(lines[j].trim());
    else if (!isDetail(lines[j])) break;
  }
  const options = [...above, cur.trimStart().slice(markLen).trim(), ...below].map(label);
  if (options.length < 2) return null;

  // The question: the nearest line above with a "?", else the nearest text.
  let title = "";
  for (let k = top; k >= Math.max(0, top - 10); k--) {
    const t = lines[k]?.replace(boxEdges, "").trim() ?? "";
    if (!t) continue;
    if (t.includes("?")) {
      title = t;
      break;
    }
    if (!title) title = t;
  }
  return { title, options, cursor: above.length };
}
