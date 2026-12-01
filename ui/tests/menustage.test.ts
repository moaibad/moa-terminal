import { test } from "node:test";
import assert from "node:assert/strict";
import { parseMenu } from "../src/modules/prompts/menuparse.ts";
import { stepBackOnScreen, toggleOnScreen, writeInOnScreen, type MenuScreen } from "../src/modules/prompts/menuselect.ts";

// Screens copied from the real TUIs (2026-12-01), read back through the
// daemon's own screen so the tests see exactly what the card sees.

// claude, a multi-select step of a two-step AskUserQuestion.
const claudeMulti = [
  "←  ☒ Warna  ☐ Bahasa  ✔ Submit  →",
  "Pilih bahasa",
  "❯ 1. [ ] TypeScript",
  "         Bahasa TypeScript",
  "  2. [ ] Python",
  "         Bahasa Python",
  "  3. [ ] Go",
  "         Bahasa Go",
  "  4. [ ] Rust",
  "         Bahasa Rust",
  "  5. [ ] Type something",
  "     Submit",
  "────────────────────────────────",
  "  6. Chat about this",
  "Enter to select · ↑/↓ to navigate · Esc to cancel",
];

// The same screen with the cursor moved onto the row that sends it.
const claudeOnSubmit = claudeMulti.map((l, i) =>
  i === 2 ? "  1. [✔] TypeScript" : i === 11 ? "❯    Submit" : l,
);

// claude, a single-select step: no row to send it, Enter does that.
const claudeSingle = [
  "←  ☐ Kota  ✔ Submit  →",
  "Pilih kota",
  "❯ 1. Jakarta",
  "     Jakarta",
  "  2. Bandung",
  "     Bandung",
  "  3. Medan",
  "     Medan",
  "  4. Type something.",
  "────────────────────────────────",
  "  5. Chat about this",
  "Enter to select · ↑/↓ to navigate · Esc to cancel",
];

// agy, the multi-select question of a two-question ask_question.
const agyMulti = [
  "Question 2/2: Pilih bahasa",
  "> 1. [ ] TypeScript",
  "  2. [ ] Python",
  "  3. [x] Go",
  "  4. [ ] Rust",
  "  5. Write-in...",
  "  ↑/↓ Navigate · ← Back · space Toggle · enter Submit All · esc Skip",
];

test("claude's multi-select step is read with its Submit row and its tabs", () => {
  const m = parseMenu(claudeMulti)!;
  assert.equal(m.multiple, true);
  assert.deepEqual(m.options, ["TypeScript", "Python", "Go", "Rust", "Type something"]);
  assert.equal(m.writeIn, 4);
  assert.equal(m.cursor, 0);
  // One past the last option: the row the cursor travels to, to send it.
  assert.equal(m.submit, 5);
  assert.deepEqual(m.steps, { at: 2, count: 2, labels: ["Warna", "Bahasa"], done: [true, false], back: true });
});

test("the cursor on the Submit row still reads the menu it belongs to", () => {
  const m = parseMenu(claudeOnSubmit)!;
  assert.deepEqual(m.options, ["TypeScript", "Python", "Go", "Rust", "Type something"]);
  assert.equal(m.submit, 5);
  assert.equal(m.cursor, 5, "past the last option: on the row that sends it");
  assert.deepEqual(m.checks, [true, false, false, false, false]);
});

test("a single-select step has no row to send it", () => {
  const m = parseMenu(claudeSingle)!;
  assert.equal(m.multiple, false);
  assert.equal(m.submit, -1, "Enter sends it");
  assert.equal(m.writeIn, 3);
  assert.equal(m.steps, null, "one question, so nothing to step through");
});

test("agy numbers its steps instead of naming them", () => {
  const m = parseMenu(agyMulti)!;
  assert.equal(m.multiple, true);
  assert.equal(m.submit, -1, "agy's Enter is Submit All");
  assert.equal(m.writeIn, 4);
  assert.deepEqual(m.checks, [false, false, true, false, false]);
  assert.deepEqual(m.steps, { at: 2, count: 2, labels: [], done: [true, false], back: true }, "its footer says \u2190 Back");
});

test("a plain menu has neither steps nor a Submit row", () => {
  const m = parseMenu(["  Do you trust this folder?", "", "> Yes, I trust this folder", "  No, exit"])!;
  assert.equal(m.submit, -1);
  assert.equal(m.steps, null);
  assert.equal(m.multiple, false);
});

test("a tab row of one step is not a form", () => {
  const m = parseMenu(["←  ☐ Kota  ✔ Submit  →", "Pilih kota", "❯ 1. Jakarta", "  2. Bandung"])!;
  assert.equal(m.steps, null, "one question is not a form to step through");
});

// A fake of claude's own list: numbered rows, a "Submit" row under them,
// Space and Enter both toggling, and a write-in row typed into in place.
function fakeClaude(labels: string[], opts: { multiple: boolean; writeIn: number }) {
  const rows = [...labels];
  const checks = rows.map(() => false);
  let cursor = 0;
  let gone = false;
  const written: string[] = [];
  const submitRow = opts.multiple ? rows.length : -1;
  const box = (i: number) => (opts.multiple ? `[${checks[i] ? "✔" : " "}] ` : "");
  const lines = () => {
    if (gone) return ["Review your answers", "❯ 1. Submit answers", "  2. Cancel"];
    const out = ["←  ☒ Warna  ☐ Bahasa  ✔ Submit  →", "Pilih bahasa"];
    rows.forEach((l, i) => {
      out.push(`${i === cursor ? "❯ " : "  "}${i + 1}. ${box(i)}${l}`, `         Tentang ${l}`);
    });
    if (submitRow >= 0) out.push(`${cursor === submitRow ? "❯    " : "     "}Submit`);
    out.push("────────────────────────────────", `  ${rows.length + 1}. Chat about this`);
    return out;
  };
  const screen: MenuScreen = {
    read: () => parseMenu(lines()),
    tail: lines,
    write(d) {
      written.push(d);
      const keys = d.match(/\x1b\[[AB]/g) ?? [];
      const last = submitRow >= 0 ? submitRow : rows.length - 1;
      for (const k of keys) cursor = Math.max(0, Math.min(last, cursor + (k.endsWith("B") ? 1 : -1)));
      if (keys.length) return;
      if (d === "\r") {
        if (cursor === submitRow) gone = true;
        else if (opts.multiple) checks[cursor] = !checks[cursor];
        else gone = true;
        return;
      }
      if (d === " " && opts.multiple && cursor < rows.length) checks[cursor] = !checks[cursor];
      else if (cursor === opts.writeIn) rows[cursor] = d; // typed into where it stands
    },
    arrow: (dir) => (dir === "up" ? "\x1b[A" : "\x1b[B"),
    sleep: async () => {},
  };
  return { screen, written, checks: () => checks, rows: () => rows, gone: () => gone };
}

const bahasa = ["TypeScript", "Python", "Go", "Rust", "Type something"];

test("a checkbox menu with a Submit row is sent from that row, not by Enter", async () => {
  const f = fakeClaude(bahasa, { multiple: true, writeIn: 4 });
  assert.equal(await toggleOnScreen(f.screen, f.screen.read()!, [0, 2]), true);
  assert.deepEqual(f.checks(), [true, false, true, false, false]);
  assert.equal(f.gone(), true, "Enter on the Submit row sent it");
  // Enter anywhere else only ticks, which is how an answer went out empty.
  assert.equal(f.written.filter((w) => w === "\r").length, 1);
});

test("claude's write-in row is typed into where it stands, then sent", async () => {
  const f = fakeClaude(bahasa, { multiple: true, writeIn: 4 });
  assert.equal(await writeInOnScreen(f.screen, f.screen.read()!, "Zig", "inline", [1]), true);
  assert.deepEqual(f.rows(), ["TypeScript", "Python", "Go", "Rust", "Zig"]);
  assert.deepEqual(f.checks(), [false, true, false, false, true], "the typed row goes out ticked");
  assert.equal(f.gone(), true);
});

test("a single-select write-in needs no Submit row: Enter picks it", async () => {
  const f = fakeClaude(["Jakarta", "Bandung", "Type something"], { multiple: false, writeIn: 2 });
  assert.equal(await writeInOnScreen(f.screen, f.screen.read()!, "Surabaya", "inline"), true);
  assert.deepEqual(f.rows(), ["Jakarta", "Bandung", "Surabaya"]);
  assert.equal(f.gone(), true);
});

test("an inline write-in that the row never took sends nothing", async () => {
  const f = fakeClaude(bahasa, { multiple: true, writeIn: -1 }); // typing goes nowhere
  const menu = f.screen.read()!;
  assert.equal(await writeInOnScreen(f.screen, { ...menu, writeIn: 4 }, "Zig", "inline"), false);
  assert.equal(f.gone(), false);
});

test("agy's step header names the question, not the list above it", () => {
  const m = parseMenu([
    "? Pilih warna",
    "? Pilih bahasa",
    "────────────────────────────────",
    "Question 1/2: Pilih warna",
    "> 1. Merah",
    "  2. Hijau",
    "  3. Write-in...",
  ])!;
  assert.equal(m.title, "Pilih warna");
});

// claude after stepping back: both tabs stay ticked, and only the question
// on screen says which one is open.
const claudeBack = [
  "←  ☒ Warna  ☒ Bahasa  ✔ Submit  →",
  "Pilih warna",
  "❯ 1. Merah",
  "     Warna merah",
  "  2. Hijau",
  "     Warna hijau",
];

test("the tab whose name is in the question is the one open", () => {
  const m = parseMenu(claudeBack)!;
  // Counting the ticks would say 2: both are answered now.
  assert.deepEqual(m.steps, { at: 1, count: 2, labels: ["Warna", "Bahasa"], done: [true, true], back: true });
});

test("a numbered form with no back key in its footer offers none", () => {
  const m = parseMenu(["Question 2/2: Pilih bahasa", "> 1. Go", "  2. Rust", "  ↑/↓ Navigate · enter Submit"])!;
  assert.equal(m.steps?.back, false);
});

// A fake of a two-step form: ← moves to the step before, as claude's tab
// row and agy's "← Back" footer both offer.
function fakeForm(opts: { back?: boolean; deaf?: boolean } = {}) {
  const steps = [
    ["Pilih kota", ["Jakarta", "Bandung"]],
    ["Pilih bahasa", ["Go", "Rust"]],
  ] as const;
  let at = 1; // 0-based
  const written: string[] = [];
  const lines = () => {
    const [title, rows] = steps[at];
    const tabs = `${opts.back === false ? " " : "←"}  ☒ Kota  ☒ Bahasa  ✔ Submit  ${opts.back === false ? " " : "→"}`;
    return [tabs, title, ...rows.map((r, i) => `${i === 0 ? "❯ " : "  "}${i + 1}. ${r}`)];
  };
  const screen: MenuScreen = {
    read: () => parseMenu(lines()),
    tail: lines,
    write(d) {
      written.push(d);
      if (!opts.deaf && d === "\x1b[D") at = Math.max(0, at - 1);
    },
    arrow: (dir) => "\x1b[" + { up: "A", down: "B", left: "D", right: "C" }[dir],
    sleep: async () => {},
  };
  return { screen, written, at: () => at };
}

test("a chip for an answered step goes back with the agent's own key", async () => {
  const f = fakeForm();
  const menu = f.screen.read()!;
  assert.equal(menu.steps?.at, 2, "the question on screen is the second one");
  assert.equal(await stepBackOnScreen(f.screen, menu, 0), true);
  assert.deepEqual(f.written, ["\x1b[D"]);
  assert.equal(f.at(), 0);
});

test("a step further on is never keyed: it is reached by answering", async () => {
  const f = fakeForm();
  const menu = { ...f.screen.read()!, steps: { at: 1, count: 2, labels: ["Kota", "Bahasa"], done: [false, false], back: true } };
  assert.equal(await stepBackOnScreen(f.screen, menu, 1), false);
  assert.deepEqual(f.written, [], "nothing pressed");
});

test("a key that moved nothing stops the walk instead of pressing again", async () => {
  const f = fakeForm({ deaf: true });
  assert.equal(await stepBackOnScreen(f.screen, f.screen.read()!, 0), false);
  assert.deepEqual(f.written, ["\x1b[D"], "pressed once, then gave up");
});
