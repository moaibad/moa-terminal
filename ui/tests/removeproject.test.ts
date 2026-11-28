import { test } from "node:test";
import assert from "node:assert/strict";
import { removeProject, type Conversation } from "../src/modules/projects/remove.ts";

const conv = (id: string): Conversation => ({ id, title: id, profile: "claude" });

test("tabs close, conversations go, then the project; failures are reported", async () => {
  const log: string[] = [];
  const r = await removeProject(["t1", "t2"], [conv("a"), conv("b")], {
    closeTab: async (id) => (log.push("close " + id), true),
    deleteConversation: async (c) => {
      log.push("delete " + c.id);
      if (c.id === "b") throw new Error("open in agy");
    },
    removeFromConfig: async () => void log.push("remove"),
    progress: () => {},
  });
  assert.deepEqual(log, ["close t1", "close t2", "delete a", "delete b", "remove"]);
  assert.equal(r.ok, true);
  assert.equal(r.failed.length, 1);
  assert.equal(r.failed[0].c.id, "b");
});

test("a tab that won't close stops everything", async () => {
  const log: string[] = [];
  const r = await removeProject(["t1"], [conv("a")], {
    closeTab: async () => false,
    deleteConversation: async () => void log.push("delete"),
    removeFromConfig: async () => void log.push("remove"),
    progress: () => {},
  });
  assert.equal(r.ok, false);
  assert.deepEqual(log, []);
});
