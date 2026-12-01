// Pure parsing of a TUI selection menu from screen lines (no dependencies,
// so it can be tested on its own).

/** A form's steps, when the screen says what they are: claude draws a tab
 *  row above the question, agy a "Question 2/3:" header. `at` is 1-based.
 *  Which step is showing is told by colour, which plain text loses, so it
 *  is taken to be the first one still unanswered. */
export interface Steps {
  at: number;
  count: number;
  labels: string[]; // [] when the screen numbers the steps without naming them
  done: boolean[];
  // Whether the screen offers a key back to an earlier step: claude draws
  // "←" over its tabs, agy's footer says "← Back". Without one, an answered
  // step can only be revisited in the terminal.
  back: boolean;
}

export interface Menu {
  title: string; // the question above the options, when found
  options: string[]; // labels, with a checkbox marker taken off
  cursor: number; // index of the selected option, or `submit` when it is on that row
  // A checkbox menu is toggled with Space and sent with Enter, where a
  // plain one is answered by Enter alone. Enter on a checkbox menu sends
  // whatever is ticked -- nothing, if the user ticked nothing.
  multiple: boolean;
  checks: boolean[]; // what is ticked now, per option
  writeIn: number; // the row that opens a field to type in, or -1
  // The row that sends the menu, standing under the options (claude draws
  // "Submit"), or -1 when Enter sends it. Its index is one past the last
  // option, which is also how far the cursor can travel.
  submit: number;
  steps: Steps | null;
}

const marker = /^([❯›>▶])\s+(?=\S)/;
const boxEdges = /^[\s│|]+|[\s│|]+$/g;
// The row under a list that sends it, rather than one more thing to pick.
const actionWord = /^(submit|next|done)\.?$/i;
const numberedRow = /^\s*\d+\.\s+\S/;
// Some TUIs put their key hints at the same column as the options ("↑/↓
// Navigate · space Toggle · enter Submit All"), where the line would read
// as one more choice. Two key-and-verb pairs say it is the footer, while an
// option that happens to start with a word like "Enter a name" has one.
const hintPair = /(?:↑\/↓|⇆|←|→|esc|enter|space|tab|ctrl\+\w)\s+[A-Za-z]/gi;

function isKeyHints(text: string): boolean {
  return (text.match(hintPair) ?? []).length >= 2;
}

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

/** What a cursor line says, with the marker taken off. */
function pointedAt(line: string): string {
  const t = line.trimStart();
  const m = t.match(marker);
  return m ? t.slice(m[0].length).trim() : "";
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

// claude's tab row over a multi-step question: "←  ☒ Warna  ☐ Bahasa  ✔ Submit  →".
const tabRow = /^←\s+(.*?)\s+→$/;
const tabItem = /^([☐☒✔✓x×])\s+(.+)$/;
// agy's header over the same thing: "Question 2/3: Pilih bahasa".
const stepHeader = /\b(?:question|step|pertanyaan)\s+(\d+)\s*\/\s*(\d+)\b/i;
// The key back to the step before, where the screen names one.
const backKey = /←\s*back\b/i;

/** The steps the screen names, from the lines above the options. */
function stepsOf(lines: string[], top: number, title: string): Steps | null {
  for (let i = top; i >= Math.max(0, top - 6); i--) {
    const t = lines[i]?.replace(boxEdges, "").trim() ?? "";
    if (!t) continue;
    const tabs = t.match(tabRow);
    if (tabs) {
      const labels: string[] = [];
      const done: boolean[] = [];
      for (const part of tabs[1].split(/\s{2,}/)) {
        const it = part.trim().match(tabItem);
        // The last tab is the form's own Submit, not a question of its own.
        if (!it || actionWord.test(it[2].trim())) continue;
        labels.push(it[2].trim());
        done.push(it[1] !== "☐");
      }
      if (labels.length < 2) continue;
      // Which tab is open is told by colour, which plain text loses. The
      // tab whose name is in the question on screen ("Kota" in "Pilih
      // kota") says it instead; stepping back would otherwise still read
      // as the last step, since the earlier tabs stay ticked.
      const named = labels.findIndex((l) => title.toLowerCase().includes(l.toLowerCase()));
      const at = named >= 0 ? named + 1 : Math.min(done.filter(Boolean).length + 1, labels.length);
      return { at, count: labels.length, labels, done, back: true };
    }
    const n = t.match(stepHeader);
    if (n) {
      const at = Number(n[1]);
      const count = Number(n[2]);
      if (count < 2 || at < 1 || at > count) continue;
      const done = Array.from({ length: count }, (_, k) => k < at - 1);
      return { at, count, labels: [], done, back: lines.some((l) => backKey.test(l)) };
    }
  }
  return null;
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

  // The cursor can sit on the row that sends the menu. That row stands on
  // its own, aligned with the labels rather than the rows, so reading the
  // menu from it would find no options at all; the last numbered row above
  // stands in for it, and the cursor is remembered as being past the end.
  let onSubmit = false;
  if (actionWord.test(pointedAt(lines[c]))) {
    let back = -1;
    for (let i = c - 1; i >= 0; i--) {
      if (numberedRow.test(lines[i])) {
        back = i;
        break;
      }
      if (lines[i].trim() === "") break;
    }
    if (back < 0) return null;
    onSubmit = true;
    c = back;
  }

  const cur = lines[c];
  const markLen = onSubmit ? 0 : cur.trimStart().match(marker)![0].length;
  const col = indentOf(cur) + markLen; // where option text starts

  // An option line starts its text at `col`; deeper lines are its description.
  const isOption = (l: string) =>
    l.trim() !== "" && indentOf(l) === col && !marker.test(l.trimStart()) && !isKeyHints(l.trim());
  const isDetail = (l: string) => l.trim() !== "" && indentOf(l) > col;

  const above: string[] = [];
  let i = c - 1;
  for (; i >= 0; i--) {
    if (isOption(lines[i])) above.unshift(lines[i].trim());
    else if (!isDetail(lines[i])) break;
  }
  const top = i;
  const below: string[] = [];
  // A description is indented past the options; so is the row that sends
  // the menu, told apart by being nothing but the word.
  let hasSubmit = onSubmit;
  for (let j = c + 1; j < lines.length; j++) {
    if (isOption(lines[j])) below.push(lines[j].trim());
    else if (isDetail(lines[j])) {
      if (actionWord.test(lines[j].trim())) hasSubmit = true;
    } else break;
  }
  const options = [...above, cur.trimStart().slice(markLen).trim(), ...below].map(label);
  if (options.length < 2) return null;

  // The question: the nearest line above with a "?", else the nearest text.
  let title = "";
  for (let k = top; k >= Math.max(0, top - 10); k--) {
    const t = lines[k]?.replace(boxEdges, "").trim() ?? "";
    if (!t) continue;
    // "Question 1/2: Pilih warna" names this step's own question. agy lists
    // every question of the form above it, each ending in "?", and the
    // nearest of those would otherwise be read as the one on screen.
    if (stepHeader.test(t)) {
      title = t.slice(t.indexOf(":") + 1).trim() || t;
      break;
    }
    if (t.includes("?")) {
      title = t;
      break;
    }
    if (!title) title = t;
  }
  const submit = hasSubmit ? options.length : -1;
  return {
    title,
    cursor: onSubmit ? options.length : above.length,
    submit,
    steps: stepsOf(lines, top, title),
    ...shape(options),
  };
}
