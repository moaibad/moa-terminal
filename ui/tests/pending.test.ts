import { test } from "node:test";
import assert from "node:assert/strict";
import { asMessage, delivered, echoes, normalize, type Pending } from "../src/modules/chat/pending.ts";
import type { Message } from "../src/core/types.ts";

const user = (id: string, text: string): Message => ({ id, role: "user", blocks: [{ kind: "text", text }] });
const bot = (id: string, text: string): Message => ({ id, role: "assistant", blocks: [{ kind: "text", text }] });
const pending = (text: string, users: number, files = 0): Pending => ({ key: "p1", text, files, at: Date.now(), users, payload: text });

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
  const p = { key: "k", text: "hi", files: 0, at: 0, users: 0, payload: "hi" };
  assert.equal(unseen(p, false, UNSEEN_MS - 1), false, "too early");
  assert.equal(unseen(p, true, UNSEEN_MS + 1), false, "agent still working");
  assert.equal(unseen(p, false, UNSEEN_MS), true);
  assert.equal(unseen({ ...p, retrying: true }, false, UNSEEN_MS + 1), false, "being sent again");
});
