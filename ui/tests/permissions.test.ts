import { test } from "node:test";
import assert from "node:assert/strict";
import { allowed, currentMode, restartBlock, usable } from "../src/modules/permissions/options.ts";

const opts = [
  { id: "manual", name: "Ask first" },
  { id: "plan", name: "Plan" },
  { id: "bypassPermissions", name: "Skip permissions", bypass: true },
];
const profile = (skipPermissions: boolean) =>
  ({ id: "c", name: "Claude", provider: "claude", skipPermissions, capabilities: {}, permissions: opts }) as never;

test("currentMode falls back to the profile's default", () => {
  assert.equal(currentMode(profile(false), "")?.name, "Ask first");
  assert.equal(currentMode(profile(true), "")?.name, "Skip permissions");
  assert.equal(currentMode(profile(true), "plan")?.name, "Plan");
  assert.equal(currentMode(profile(true), "gone")?.name, "gone");
  assert.equal(currentMode(undefined, ""), undefined);
});

test("bypass modes need skipPermissions", () => {
  assert.equal(allowed(profile(false), opts[2]), false);
  assert.equal(allowed(profile(true), opts[2]), true);
  assert.equal(allowed(profile(false), opts[1]), true);
  assert.equal(usable(profile(false), "bypassPermissions"), "");
  assert.equal(usable(profile(true), "bypassPermissions"), "bypassPermissions");
  assert.equal(usable(profile(false), "plan"), "plan");
  assert.equal(usable(profile(false), "gone"), "");
  assert.equal(usable(undefined, "plan"), "");
});

test("restartBlock follows the model picker's rules", () => {
  const ok = { running: true, started: true, unknown: false, busy: false, resumable: true };
  assert.equal(restartBlock(ok), "");
  assert.match(restartBlock({ ...ok, running: false }), /ended/);
  assert.match(restartBlock({ ...ok, busy: true }), /working/);
  assert.match(restartBlock({ ...ok, unknown: true }), /Loading/);
  assert.match(restartBlock({ ...ok, resumable: false }), /resumed/);
  assert.equal(restartBlock({ ...ok, started: false, resumable: false }), "");
});
