import { test } from "node:test";
import assert from "node:assert/strict";
import { asMessage, CLOCK_SKEW_MS, delivered, echoes, healDue, HEAL_STEPS_MS, mayHaveArrived, normalize, rebase, type Pending } from "../src/modules/chat/pending.ts";
import type { Message } from "../src/core/types.ts";

const user = (id: string, text: string): Message => ({ id, role: "user", blocks: [{ kind: "text", text }] });
const bot = (id: string, text: string): Message => ({ id, role: "assistant", blocks: [{ kind: "text", text }] });
const pending = (text: string, users: number, files = 0, at = Date.now()): Pending => ({ key: "p1", text, files, at, since: at, users, payload: text });
const stamped = (m: Message, ms: number): Message => ({ ...m, time: new Date(ms).toISOString() });

test("a sent message is delivered once a newer user message carries it", () => {
  const before = [user("1", "Test"), bot("2", "Halo")];
  const p = pending("ada file apa aja di project ini?", 1);
  assert.equal(delivered(p, before), false);
  assert.equal(delivered(p, [...before, user("3", "ada file apa aja di project ini?")]), true);
});

test("the same text sent before doesn't count", () => {
  const msgs = [user("1", "Test"), bot("2", "Halo")];
  assert.equal(delivered(pending("Test", 1), msgs), false);
});

test("claude's image placeholder and line breaks are ignored", () => {
  const p = pending("What text is written in the attached image?", 0, 1);
  assert.equal(delivered(p, [user("1", "[Image #1]What text is written\nin the attached image?")]), true);
  assert.equal(normalize("  A\n\nB  "), "a b");
});

test("attachments alone are delivered by any newer user message", () => {
  assert.equal(delivered(pending("", 0, 2), [user("1", "[Image #1]")]), true);
});

test("slash commands are not echoed", () => {
  assert.equal(echoes("/model", 0), false);
  assert.equal(echoes("hello", 0), true);
  assert.equal(echoes("", 1), true);
  assert.equal(echoes("  ", 0), false);
});

test("the bubble mentions attachments", () => {
  const m = asMessage(pending("look", 0, 2));
  assert.equal(m.role, "user");
  assert.match(m.blocks[0].text ?? "", /look\n\n📎 2 attachments/);
});

test("a message the agent never showed offers Retry once it is idle", async () => {
  const { unseen, UNSEEN_MS } = await import("../src/modules/chat/pending.ts");
  const p = { key: "k", text: "hi", files: 0, at: 0, since: 0, users: 0, payload: "hi" };
  assert.equal(unseen(p, false, UNSEEN_MS - 1), false, "too early");
  assert.equal(unseen(p, true, UNSEEN_MS + 1), false, "agent still working");
  assert.equal(unseen(p, false, UNSEEN_MS), true);
  assert.equal(unseen({ ...p, retrying: true }, false, UNSEEN_MS + 1), false, "being sent again");
});

test("after /clear a smaller transcript still clears the bubble by its time", () => {
  const t = Date.parse("2026-01-01T10:00:00Z");
  const p = pending("next question", 5, 0, t);
  // The new conversation holds only the message itself: one user message.
  assert.equal(delivered(p, [stamped(user("n1", "next question"), t + 800)]), true);
});

test("an older copy with a time doesn't count, even before the chat was loaded", () => {
  const t = Date.parse("2026-01-01T10:00:00Z");
  const p = pending("continue", -1, 0, t);
  assert.equal(delivered(p, [stamped(user("o1", "continue"), t - 60_000)]), false);
  assert.equal(delivered(p, [stamped(user("o1", "continue"), t - CLOCK_SKEW_MS + 1)]), true, "whole-second stamps");
});

test("without times, a reset to a smaller conversation rebases the count", () => {
  const p = pending("next question", 5);
  rebase(p, [user("n1", "next question")], true, false);
  assert.equal(p.users, 0);
  assert.equal(delivered(p, [user("n1", "next question")]), true);
});

test("a not-ready or bigger snapshot leaves the count alone", () => {
  const p = pending("hi", 2);
  rebase(p, [user("1", "a"), user("2", "b"), user("3", "c")], true, false);
  assert.equal(p.users, 2);
  rebase(p, [], false, false); // the empty reset of a daemon that just restarted
  assert.equal(p.users, 2);
});

test("a message sent before the first snapshot is counted against it", () => {
  const old = [user("1", "continue"), bot("2", "ok"), user("3", "status?")];
  const p = pending("continue", -1);
  assert.equal(delivered(p, old), false, "no baseline yet");
  rebase(p, old, true, true);
  assert.equal(p.users, 2);
  assert.equal(delivered(p, old), false, "an old copy doesn't clear it");
  const q = pending("status?", -1);
  rebase(q, old, true, true);
  assert.equal(delivered(q, old), true, "it landed before the snapshot was taken");
});

test("healing backs off and gives up", () => {
  const [a, b, c] = HEAL_STEPS_MS;
  assert.equal(healDue(undefined, 0, false, a), false, "too early");
  assert.equal(healDue(undefined, 0, false, a + 1), true);
  assert.equal(healDue(undefined, 0, true, a + 1), false, "not while the agent works");
  const once = { count: 1, last: a + 1 };
  assert.equal(healDue(once, 0, false, a + b), false);
  assert.equal(healDue(once, 0, false, a + 1 + b), true);
  const twice = { count: 2, last: a + 1 + b };
  assert.equal(healDue(twice, 0, false, a + b + c), false);
  assert.equal(healDue(twice, 0, false, a + 1 + b + c), true);
  assert.equal(healDue({ count: 3, last: 0 }, 0, false, 10 * 60_000), false, "gave up");
});

test("only a lost connection or a timeout may have arrived", () => {
  assert.match(mayHaveArrived("daemon connection lost"), /may have arrived/);
  assert.match(mayHaveArrived("no answer from the daemon (input.text)"), /may still have arrived/);
  assert.equal(mayHaveArrived("daemon is not connected"), "", "never sent");
  assert.equal(mayHaveArrived("a dialog opened while your message was being typed: it was not sent"), "");
});

test("a !command clears when its shell block arrives", () => {
  const p = pending("!git status", 0);
  const shell: Message = { id: "s1", role: "user", blocks: [{ kind: "shell", text: "git status" }] };
  assert.equal(delivered(p, [shell]), true);
});

test("a replaced conversation of the same size rebases the count", async () => {
  const { rebase } = await import("../src/modules/chat/pending.ts");
  const p = pending("after clear", 1);
  const fresh = [user("n1", "after clear")];
  assert.equal(delivered(p, fresh), false);
  rebase(p, fresh, true, false, true);
  assert.equal(delivered(p, fresh), true);
});
