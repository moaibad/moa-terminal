import { test } from "node:test";
import assert from "node:assert/strict";
import { parseMenu } from "../src/modules/prompts/menuparse.ts";
import { toggleOnScreen, writeInOnScreen, type MenuScreen } from "../src/modules/prompts/menuselect.ts";

// Antigravity asking several things at once, as it draws them.
const agy = [
  "  Question 1/1: Aksi apa saja yang ingin aku lakukan di okanote sekarang?",
  "",
  "❯ [ ] (Recommended) Ambil snapshot halaman Akun",
  "  [ ] Ambil screenshot halaman Akun",
  "  [ ] Pindah ke halaman Transaksi (/transactions)",
  "  [ ] Kembali ke Beranda (/summary)",
  "  Write-in...",
];

test("a checkbox menu is read as one, with its write-in row", () => {
  const m = parseMenu(agy)!;
  assert.equal(m.multiple, true);
  assert.equal(m.writeIn, 4);
  assert.equal(m.title, "Question 1/1: Aksi apa saja yang ingin aku lakukan di okanote sekarang?");
  // The box is off the label, so a tick doesn't change what the menu is.
  assert.deepEqual(m.options, [
    "(Recommended) Ambil snapshot halaman Akun",
    "Ambil screenshot halaman Akun",
    "Pindah ke halaman Transaksi (/transactions)",
    "Kembali ke Beranda (/summary)",
    "Write-in...",
  ]);
  assert.deepEqual(m.checks, [false, false, false, false, false]);
});

test("one bracketed option among plain ones is not a checkbox menu", () => {
  const m = parseMenu(["  Pick one?", "", "❯ [ ] odd one out", "  plain", "  also plain"])!;
  assert.equal(m.multiple, false);
  assert.equal(m.options[0], "[ ] odd one out"); // left as read
});

test("a ticked box reads as ticked", () => {
  const m = parseMenu(["  Pick?", "", "❯ [x] on", "  [ ] off", "  [✓] also on"])!;
  assert.deepEqual(m.checks, [true, false, true]);
  assert.equal(m.writeIn, -1);
});

// A fake checkbox TUI: arrows move, Space toggles the row under the cursor.
function fakeBoxes(lines: string[], opts: { entersAway?: boolean } = {}) {
  let cur = parseMenu(lines);
  const checks = [...(cur?.checks ?? [])];
  let cursor = cur?.cursor ?? 0;
  let gone = false;
  const written: string[] = [];
  const screen: MenuScreen = {
    read: () => (gone || !cur ? null : { ...cur, options: [...cur.options], checks: [...checks], cursor }),
    write(d) {
      written.push(d);
      for (const k of d.match(/\x1b\[[AB]/g) ?? []) {
        cursor = Math.max(0, Math.min((cur?.options.length ?? 1) - 1, cursor + (k.endsWith("B") ? 1 : -1)));
      }
      if (d === " ") checks[cursor] = !checks[cursor];
      if (d === "\r" && opts.entersAway) gone = true;
    },
    arrow: (dir) => (dir === "up" ? "\x1b[A" : "\x1b[B"),
    sleep: async () => {},
  };
  return { screen, written, checks: () => checks };
}

test("ticking sends Space on each wanted row, then Enter", async () => {
  const { screen, written, checks } = fakeBoxes(agy);
  const menu = parseMenu(agy)!;
  assert.equal(await toggleOnScreen(screen, menu, [1, 3]), true);
  assert.deepEqual(checks(), [false, true, false, true, false]); // the write-in row has no box
  assert.deepEqual(written, ["\x1b[B", " ", "\x1b[B\x1b[B", " ", "\r"]);
});

test("a row already as asked is left alone", async () => {
  const lines = ["  Pick?", "", "❯ [x] one", "  [ ] two"];
  const { screen, written } = fakeBoxes(lines);
  assert.equal(await toggleOnScreen(screen, parseMenu(lines)!, [0]), true);
  assert.deepEqual(written, ["\r"]); // nothing to toggle, just send
});

test("ticking refuses a menu that isn't checkboxes", async () => {
  const lines = ["  Pick?", "", "❯ one", "  two"];
  const { screen, written } = fakeBoxes(lines);
  assert.equal(await toggleOnScreen(screen, parseMenu(lines)!, [1]), false);
  assert.deepEqual(written, []);
});

test("ticking gives up when the menu is gone", async () => {
  const { screen } = fakeBoxes(agy);
  const menu = parseMenu(agy)!;
  const other = { ...menu, title: "Something else?" };
  assert.equal(await toggleOnScreen(screen, other, [1]), false);
});

test("write-in moves to its row, opens the field, types and sends", async () => {
  const { screen, written } = fakeBoxes(agy, { entersAway: true });
  const menu = parseMenu(agy)!;
  assert.equal(await writeInOnScreen(screen, menu, "buka halaman Laporan"), true);
  assert.deepEqual(written, ["\x1b[B\x1b[B\x1b[B\x1b[B", "\r", "buka halaman Laporan", "\r"]);
});

test("write-in types nothing when no field opened", async () => {
  const { screen, written } = fakeBoxes(agy); // Enter leaves the menu up
  assert.equal(await writeInOnScreen(screen, parseMenu(agy)!, "halo"), false);
  assert.deepEqual(written, ["\x1b[B\x1b[B\x1b[B\x1b[B", "\r"]);
});

test("write-in needs a row and some text", async () => {
  const lines = ["  Pick?", "", "❯ one", "  two"];
  const { screen, written } = fakeBoxes(lines, { entersAway: true });
  assert.equal(await writeInOnScreen(screen, parseMenu(lines)!, "halo"), false);
  assert.equal(await writeInOnScreen(screen, parseMenu(agy)!, "   "), false);
  assert.deepEqual(written, []);
});

test("a newline in a write-in answer never sends the field early", async () => {
  const { screen, written } = fakeBoxes(agy, { entersAway: true });
  assert.equal(await writeInOnScreen(screen, parseMenu(agy)!, "satu\ndua"), true);
  assert.equal(written[2], "satu dua");
});
