import { test } from "node:test";
import assert from "node:assert/strict";
import { sameMenu, selectOnScreen, type MenuScreen } from "../src/modules/prompts/menuselect.ts";

type Menu = { title: string; options: string[]; cursor: number };

// A fake TUI: arrow keys move the cursor; `swap` replaces the menu after
// the given number of reads (another dialog took its place).
function fakeScreen(menu: Menu | null, swap?: { after: number; to: Menu | null }) {
  let cur = menu ? { ...menu } : null;
  let reads = 0;
  const written: string[] = [];
  const screen: MenuScreen = {
    read() {
      reads++;
      if (swap && reads > swap.after) cur = swap.to;
      return cur ? { ...cur, options: [...cur.options] } : null;
    },
    tail: () => (cur ? [cur.title, ...cur.options] : []),
    write(d) {
      written.push(d);
      if (!cur) return;
      for (const k of d.match(/\x1b\[[AB]/g) ?? []) {
        cur.cursor = Math.max(0, Math.min(cur.options.length - 1, cur.cursor + (k.endsWith("B") ? 1 : -1)));
      }
    },
    arrow: (dir) => (dir === "up" ? "\x1b[A" : "\x1b[B"),
    sleep: async () => {},
  };
  return { screen, written };
}

const trust: Menu = { title: "Do you trust the contents of this project?", options: ["Yes, I trust this folder", "No, exit"], cursor: 0 };

test("moves to the option and presses Enter once confirmed", async () => {
  const { screen, written } = fakeScreen(trust);
  assert.equal(await selectOnScreen(screen, trust, 1), true);
  assert.deepEqual(written, ["\x1b[B", "\r"]);
});

test("presses nothing when another menu with the same options replaced it", async () => {
  const other = { ...trust, title: "Allow bypass permissions mode?" };
  const { screen, written } = fakeScreen(other);
  assert.equal(await selectOnScreen(screen, trust, 0), false);
  assert.deepEqual(written, []);
});

test("presses nothing when the options differ", async () => {
  const other = { ...trust, options: ["Yes, I trust this folder", "No, exit", "Always"] };
  const { screen, written } = fakeScreen(other);
  assert.equal(await selectOnScreen(screen, trust, 0), false);
  assert.deepEqual(written, []);
});

test("no Enter when the menu changes after moving", async () => {
  const { screen, written } = fakeScreen(trust, { after: 1, to: { ...trust, title: "Something else?" } });
  assert.equal(await selectOnScreen(screen, trust, 1), false);
  assert.ok(!written.includes("\r"));
});

test("no Enter when the menu is gone", async () => {
  const { screen, written } = fakeScreen(null);
  assert.equal(await selectOnScreen(screen, trust, 0), false);
  assert.deepEqual(written, []);
});

test("an out-of-range target answers nothing", async () => {
  const { screen, written } = fakeScreen(trust);
  assert.equal(await selectOnScreen(screen, trust, 5), false);
  assert.deepEqual(written, []);
});

test("sameMenu compares title and every option in order", () => {
  assert.equal(sameMenu(trust, { ...trust, cursor: 1 }), true);
  assert.equal(sameMenu(trust, { ...trust, options: [...trust.options].reverse() }), false);
  assert.equal(sameMenu(trust, { ...trust, title: "" }), false);
});
