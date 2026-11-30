import { test } from "node:test";
import assert from "node:assert/strict";
import { buttonSlots, elapsed, offsetMinutes, offsetParts, sessionCount, statusText } from "../src/modules/discord/presence.ts";

test("the elapsed timer reads like Discord's", () => {
  assert.equal(elapsed(1000, 1000_000 + 309_000), "05:09");
  assert.equal(elapsed(0, 3723_000), "1:02:03");
  assert.equal(elapsed(5000, 1000), "00:00"); // a clock behind the daemon's
});

test("the dialog always edits two button slots", () => {
  assert.deepEqual(buttonSlots([]), [{ label: "", url: "" }, { label: "", url: "" }]);
  const saved = [{ label: "GitHub", url: "https://github.com" }];
  const slots = buttonSlots(saved);
  slots[0].label = "x";
  assert.equal(saved[0].label, "GitHub", "slots are copies");
  assert.equal(slots.length, 2);
});

test("the connection line", () => {
  assert.deepEqual(statusText({ state: "connected", user: "Moa" }), { text: "Connected as Moa", tone: "ok" });
  assert.equal(statusText({ state: "connected", user: "Moa", error: "bad asset" }).tone, "warn");
  assert.equal(statusText({ state: "noDiscord" }).tone, "warn");
  assert.equal(statusText({ state: "off" }).text, "Off");
});

test("the timer offset is edited as hours and minutes", () => {
  assert.deepEqual(offsetParts(195), { h: 3, m: 15 });
  assert.deepEqual(offsetParts(), { h: 0, m: 0 });
  assert.equal(offsetMinutes(3, 15), 195);
  assert.equal(offsetMinutes(0, 90), 90, "minutes past 59 carry over");
  assert.equal(offsetMinutes(NaN, 5), 5, "a blank field is 0");
  assert.equal(offsetMinutes(-2, 0), 0);
  assert.equal(offsetMinutes(5000, 0), 999 * 60);
});

test("a typed session count stays within 1..999", () => {
  assert.equal(sessionCount(12), 12);
  assert.equal(sessionCount(0), 1);
  assert.equal(sessionCount(NaN), 1);
  assert.equal(sessionCount(4000), 999);
  assert.equal(sessionCount(2.7), 2);
});
