import { test } from "node:test";
import assert from "node:assert/strict";
import { activityLabel, activityLine, DEBOUNCE_MS, formatElapsed, GAP_MS, track, turnStart } from "../src/modules/chat/activity.ts";

const user = (id: string, time?: string) => ({ id, role: "user", time, blocks: [{ kind: "text", text: "hi" }] }) as never;
const tool = (title: string, status: string) => ({ kind: "tool", tool: { id: title, name: "Bash", title, status } });
const asst = (id: string, ...blocks: object[]) => ({ id, role: "assistant", blocks }) as never;

test("label is the running tool, else Thinking", () => {
  assert.equal(activityLabel([]), "Thinking");
  assert.equal(activityLabel([user("u")]), "Thinking");
  assert.equal(activityLabel([user("u"), asst("a", tool("Running npm test", "running"))]), "Running npm test");
  assert.equal(activityLabel([user("u"), asst("a", tool("Reading main.go", "done"), { kind: "text", text: "x" })]), "Thinking");
  assert.equal(activityLabel([user("u"), asst("a", tool("Reading a.go", "running"), tool("Reading b.go", "done"))]), "Reading a.go");
  // A tool left running in an earlier turn is not this turn's.
  assert.equal(activityLabel([asst("a", tool("Running x", "running")), user("u")]), "Thinking");
  // Only the latest assistant message counts.
  assert.equal(activityLabel([user("u"), asst("a", tool("Running x", "running")), asst("b", { kind: "text", text: "y" })]), "Thinking");
});

test("durations", () => {
  assert.equal(formatElapsed(-5), "0s");
  assert.equal(formatElapsed(12_400), "12s");
  assert.equal(formatElapsed(185_000), "3m 05s");
  assert.equal(formatElapsed(3_720_000), "1h 02m");
});

test("busy tracking keeps short gaps in one turn", () => {
  let t = track(undefined, false, 1000, 0);
  t = track(t, true, 10_000, 0);
  assert.deepEqual([t.since, t.floor], [10_000, 1000]);
  t = track(t, false, 20_000, 0);
  t = track(t, true, 20_000 + GAP_MS - 1, 0);
  assert.equal(t.since, 10_000, "a short pause is the same turn");
  t = track(t, false, 30_000, 0);
  t = track(t, true, 40_000, 0);
  assert.deepEqual([t.since, t.floor], [40_000, 30_000]);
});

test("elapsed runs from the turn's user message", () => {
  const t = track(track(undefined, false, 0, 0), true, 10_000, 0);
  const msgs = [user("u", new Date(9_000).toISOString())];
  assert.deepEqual(turnStart(msgs, t), { at: 9_000, confirmed: true });
  assert.deepEqual(activityLine(msgs, t, 21_000), { label: "Thinking", elapsed: "12s" });
  // An old message (before the turn's floor) doesn't count.
  const late = track(track(track(t, false, 50_000, 0), true, 60_000, 0), true, 60_000, 0);
  assert.deepEqual(turnStart(msgs, late), { at: 60_000, confirmed: false });
});

test("a burst right after opening is debounced", () => {
  const opened = 100_000;
  const t = track(undefined, true, opened + 50, opened);
  const old = [user("u", new Date(opened - 3_600_000).toISOString())];
  assert.equal(activityLine(old, t, opened + 50 + DEBOUNCE_MS - 1), null);
  assert.deepEqual(activityLine(old, t, opened + 50 + 2000), { label: "Thinking", elapsed: "2s" });
  assert.equal(activityLine(old, track(t, false, opened + 400, opened), opened + 5000), null);
});
