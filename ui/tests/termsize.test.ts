import { test } from "node:test";
import assert from "node:assert/strict";
import { cellsFor, guessSize, type Fit } from "../src/modules/terminal/size.ts";

test("cellsFor leaves room for padding and the scrollbar", () => {
  // 8px left padding + 14px scrollbar, 6px top padding.
  assert.deepEqual(cellsFor(822, 606, 8, 20), { cols: 100, rows: 30 });
  assert.equal(cellsFor(0, 600, 8, 20), null);
  assert.deepEqual(cellsFor(100, 50, 8, 20), { cols: 20, rows: 5 }); // clamped
});

const fit: Fit = { cols: 99, rows: 29, w: 822, h: 606, cellW: 8, cellH: 20, font: "14 mono" };
const frame = (w: number, h: number) => ({ clientWidth: w, clientHeight: h }) as HTMLElement;

test("guessSize reuses the last fit for the same frame", () => {
  assert.deepEqual(guessSize(frame(822, 606), fit, 14, "mono"), { cols: 99, rows: 29 });
});

test("guessSize scales with the last fit's cell size when the frame changed", () => {
  assert.deepEqual(guessSize(frame(1622, 806), fit, 14, "mono"), { cols: 200, rows: 40 });
});

test("guessSize falls back to the last fit without a measurable frame", () => {
  assert.deepEqual(guessSize(null, fit, 14, "mono"), { cols: 99, rows: 29 });
  assert.equal(guessSize(null, null, 14, "mono"), null);
});
