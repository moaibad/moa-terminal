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

// A fake TUI: arrows move, Space toggles the row under the cursor. `field`
// is what Enter on the write-in row does — agy keeps its list on screen and
// adds "Your answer:" under it ("under"), another TUI might replace the
// menu ("instead"), and "none" is an Enter that does nothing at all.
// `absorb` is what claude does when the field is sent: the text becomes the
// row itself, ticked, and the menu stays up waiting to be sent.
function fakeBoxes(lines: string[], opts: { field?: "under" | "instead" | "none"; absorb?: boolean } = {}) {
  let cur = parseMenu(lines);
  const checks = [...(cur?.checks ?? [])];
  let cursor = cur?.cursor ?? 0;
  let extra: string[] = [];
  let gone = false;
  let field = false;
  let typed = "";
  const written: string[] = [];
  const screen: MenuScreen = {
    read: () => (gone || !cur ? null : { ...cur, options: [...cur.options], checks: [...checks], cursor }),
    tail: () => (gone ? ["Your answer:"] : cur ? [cur.title, ...cur.options, ...extra] : []),
    write(d) {
      written.push(d);
      const keys = d.match(/\x1b\[[AB]/g) ?? [];
      for (const k of keys) {
        cursor = Math.max(0, Math.min((cur?.options.length ?? 1) - 1, cursor + (k.endsWith("B") ? 1 : -1)));
      }
      if (keys.length) return;
      if (d === "\r") {
        if (field) {
          field = false;
          extra = [];
          if (opts.absorb && cur && cur.writeIn >= 0) {
            const at = cur.writeIn;
            cur = { ...cur, options: cur.options.map((o, i) => (i === at ? typed : o)), writeIn: -1 };
            checks[at] = true;
          }
        } else if (cursor === cur?.writeIn) {
          if (opts.field === "under") {
            extra = ["Your answer:", "enter Submit · esc Back"];
            field = true;
          }
          if (opts.field === "instead") {
            gone = true;
            field = true;
          }
        }
        return;
      }
      if (field) typed = d;
      else if (d === " ") checks[cursor] = !checks[cursor];
    },
    arrow: (dir) => (dir === "up" ? "\x1b[A" : "\x1b[B"),
    sleep: async () => {},
  };
  return { screen, written, checks: () => checks, options: () => cur?.options ?? [] };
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

// agy's own screen, as it draws a write-in row (numbered, cursor at left).
const agySingle = [
  "Question 1/2: Halaman okanote mana yang mau dibuka?",
  "",
  "> 1. (Recommended) Transaksi (/transactions)",
  "  2. Akun (/accounts)",
  "  3. Atur (/configuration)",
  "  4. Tetap di Beranda (/summary)",
  "  5. Write-in...",
];

test("write-in types even though the list stays on screen (agy)", async () => {
  const { screen, written } = fakeBoxes(agySingle, { field: "under" });
  const menu = parseMenu(agySingle)!;
  assert.equal(await writeInOnScreen(screen, menu, "buka halaman Laporan"), true);
  assert.deepEqual(written, ["\x1b[B\x1b[B\x1b[B\x1b[B", "\r", "buka halaman Laporan", "\r"]);
});

test("write-in types when the field replaces the menu", async () => {
  const { screen, written } = fakeBoxes(agy, { field: "instead" });
  assert.equal(await writeInOnScreen(screen, parseMenu(agy)!, "halo"), true);
  assert.equal(written[2], "halo");
});

test("write-in types nothing when the screen never moved", async () => {
  const { screen, written } = fakeBoxes(agy, { field: "none" });
  assert.equal(await writeInOnScreen(screen, parseMenu(agy)!, "halo"), false);
  assert.deepEqual(written, ["\x1b[B\x1b[B\x1b[B\x1b[B", "\r"]);
});

test("write-in needs a row and some text", async () => {
  const lines = ["  Pick?", "", "❯ one", "  two"];
  const { screen, written } = fakeBoxes(lines, { field: "under" });
  assert.equal(await writeInOnScreen(screen, parseMenu(lines)!, "halo"), false);
  assert.equal(await writeInOnScreen(screen, parseMenu(agy)!, "   "), false);
  assert.deepEqual(written, []);
});

test("a newline in a write-in answer never sends the field early", async () => {
  const { screen, written } = fakeBoxes(agy, { field: "under", absorb: true });
  assert.equal(await writeInOnScreen(screen, parseMenu(agy)!, "satu\ndua"), true);
  assert.equal(written[2], "satu dua");
});

test("a write-in that lands in a checkbox menu is sent, not left ticked", async () => {
  const { screen, written, checks, options } = fakeBoxes(agy, { field: "under", absorb: true });
  const menu = parseMenu(agy)!;
  assert.equal(await writeInOnScreen(screen, menu, "Nanas dan Nangka", [1]), true);
  assert.equal(options()[4], "Nanas dan Nangka");
  // The typed row stays ticked, the card's own tick goes with it, and the
  // menu is sent: Enter on the field alone only filled the row in.
  assert.deepEqual(checks(), [false, true, false, false, true]);
  assert.equal(written.at(-1), "\r");
  assert.equal(written.filter((w) => w === " ").length, 1, "only the row the card ticked");
});

test("a write-in the checkbox menu never took is not sent", async () => {
  const { screen, written } = fakeBoxes(agy, { field: "under" }); // Enter leaves the row as it was
  assert.equal(await writeInOnScreen(screen, parseMenu(agy)!, "halo"), false);
  assert.equal(written.filter((w) => w === " ").length, 0);
});

test("claude's boxed free-text row is a field, not a tick", () => {
  const m = parseMenu([
    "  Tes pilihan ganda: buah apa saja yang Anda suka?",
    "",
    "❯ [ ] Mangga",
    "  [ ] Durian",
    "  [ ] Pisang",
    "  [ ] Semangka",
    "  [ ] Type something",
  ])!;
  assert.equal(m.multiple, true);
  assert.equal(m.writeIn, 4);
  assert.equal(m.options[4], "Type something");
});

test('a whole-label "Other" is a field; "Other databases" is an option', () => {
  const field = parseMenu(["  Pick?", "", "❯ Postgres", "  MySQL", "  Other"])!;
  assert.equal(field.writeIn, 2);
  const opt = parseMenu(["  Pick?", "", "❯ Postgres", "  MySQL", "  Other databases"])!;
  assert.equal(opt.writeIn, -1);
});

test("a boxed write-in row is never ticked by Space", async () => {
  const lines = ["  Pick?", "", "❯ [ ] Mangga", "  [ ] Durian", "  [ ] Type something"];
  const { screen, written } = fakeBoxes(lines, { field: "under" });
  // Asking for every row, the field row included, must still skip it.
  assert.equal(await toggleOnScreen(screen, parseMenu(lines)!, [0, 1, 2]), true);
  assert.deepEqual(written, [" ", "\x1b[B", " ", "\r"]);
});
