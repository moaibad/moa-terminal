import { test } from "node:test";
import assert from "node:assert/strict";
import { buttonSlots, elapsed, statusText } from "../src/modules/discord/presence.ts";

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
