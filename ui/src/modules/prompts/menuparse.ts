// Pure parsing of a TUI selection menu from screen lines (no dependencies,
// so it can be tested on its own).

export interface Menu {
  title: string; // the question above the options, when found
  options: string[]; // labels, with a checkbox marker taken off
  cursor: number; // index of the selected option
  // A checkbox menu is toggled with Space and sent with Enter, where a
  // plain one is answered by Enter alone. Enter on a checkbox menu sends
  // whatever is ticked -- nothing, if the user ticked nothing.
  multiple: boolean;
  checks: boolean[]; // what is ticked now, per option
  writeIn: number; // the row that opens a field to type in, or -1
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

// "[ ]", "[x]", "[✓]" at the head of a row. A radio marker ("( )") is left
// alone: those rows are still picked one at a time, with Enter.
const checkbox = /^\[([ xX*✓✔])\]\s*/;
// Each agent words its free-text row differently: agy "Write-in...",
// claude "Type something". A row whose whole label is "Other" or "Custom"
// counts too, but only whole: "Other databases" is an option, not a field.
const writeInRow = /^(write[-\s]?in|type (?:something|in|your own|your answer)|enter (?:your )?own|custom answer)\b/i;
const writeInOnly = /^(other|custom|write in|type something)\s*(\.{3}|…)?$/i;

function isWriteIn(label: string): boolean {
  const l = label.replace(checkbox, "").trim();
  return writeInRow.test(l) || writeInOnly.test(l);
}

/** How the rows are answered: ticked with Space, or picked with Enter. */
function shape(options: string[]): Pick<Menu, "options" | "multiple" | "checks" | "writeIn"> {
  const writeIn = options.findIndex(isWriteIn);
  const boxes = options.map((o) => o.match(checkbox));
  // Every row but the write-in one carries a box, and at least two do: one
  // "[ ]" inside an ordinary option's text says nothing about the rest.
  // claude boxes its write-in row like the rest; agy leaves it bare. Either
  // way the row is a field, not a tick.
  const multiple = boxes.filter(Boolean).length >= 2 && boxes.every((b, i) => !!b || i === writeIn);
  // Stripping only a checkbox menu keeps every other menu's labels as they
  // were read. It also keeps a menu's signature still while it is ticked,
  // so a card the user is filling in isn't taken for a new prompt.
  return {
    options: multiple ? options.map((o, i) => (boxes[i] ? o.slice(boxes[i]![0].length) : o)) : options,
    multiple,
    checks: boxes.map((b) => !!b && b[1].trim() !== ""),
    writeIn,
  };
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
  return { title, cursor: above.length, ...shape(options) };
}
