import { test } from "node:test";
import assert from "node:assert/strict";
import { grouped, left, tightest, tightestWindow, untilReset } from "../src/modules/usage/format.ts";

const w = (group: string, name: string, pct: number, kind: "used" | "remaining", disabled = false) =>
  ({ group, name, pct, kind, disabled, resetsAt: "" }) as never;

test("left reads used and remaining the same way", () => {
  assert.equal(left(w("", "5 hours", 30, "used")), 70);
  assert.equal(left(w("", "5 hours", 70, "remaining")), 70);
  assert.equal(left(w("", "x", 130, "used")), 0);
});

test("tightest skips disabled windows", () => {
  assert.equal(tightest([w("a", "Weekly", 25, "remaining"), w("a", "5 hours", 97, "remaining"), w("b", "5 hours", 0, "remaining", true)]), 25);
  assert.equal(tightest([w("b", "5 hours", 0, "remaining", true)]), null);
  assert.equal(tightest([]), null);
});

test("tightestWindow names the window with the least left", () => {
  const ws = [w("a", "Weekly", 25, "remaining"), w("a", "5 hours", 90, "used"), w("b", "Off", 0, "remaining", true)];
  assert.equal(tightestWindow(ws)?.name, "5 hours");
  assert.equal(tightestWindow([w("b", "Off", 0, "remaining", true)]), null);
  assert.equal(tightestWindow(null), null);
});

test("null windows (first poll failed) read as none", () => {
  assert.equal(tightest(null), null);
  assert.deepEqual(grouped(null), []);
  assert.deepEqual(grouped(undefined), []);
});

test("grouped keeps order", () => {
  const g = grouped([w("Gemini", "Weekly", 1, "used"), w("Claude", "Weekly", 1, "used"), w("Gemini", "5 hours", 1, "used")]);
  assert.deepEqual(g.map(([k, ws]) => [k, ws.length]), [["Gemini", 2], ["Claude", 1]]);
});

test("untilReset", () => {
  const now = Date.parse("2026-11-28T00:00:00Z");
  assert.equal(untilReset("2026-12-02T20:00:00Z", now), "4d 20h");
  assert.equal(untilReset("2026-11-28T03:05:00Z", now), "3h 5m");
  assert.equal(untilReset("2026-11-28T00:28:00Z", now), "28m");
  assert.equal(untilReset("2026-11-27T00:00:00Z", now), "");
  assert.equal(untilReset(undefined, now), "");
});

test("the summary uses the provider's own models: agy's Gemini group", async () => {
  const { summaryWindow } = await import("../src/modules/usage/format.ts");
  const agy = [
    w("Gemini Models", "Weekly", 25, "remaining"),
    w("Gemini Models", "5 hours", 97, "remaining"),
    w("Claude and GPT models", "Weekly", 0, "remaining"),
    w("Claude and GPT models", "5 hours", 0, "remaining", true),
  ];
  const s = summaryWindow(agy);
  assert.equal(s?.group, "Gemini Models");
  assert.equal(s?.name, "Weekly");
  // One group (claude): its tightest, as before.
  assert.equal(summaryWindow([w("", "5 hours", 84, "remaining"), w("", "Weekly", 63, "remaining")])?.name, "Weekly");
  // First group all disabled: the tightest of all.
  assert.equal(summaryWindow([w("a", "x", 0, "remaining", true), w("b", "y", 40, "remaining")])?.name, "y");
});
