import { test } from "node:test";
import assert from "node:assert/strict";
import { applyInsert, formatFile, rankCommands, tokenAt } from "../src/modules/commands/composer.ts";

test("slash only as the first character, while the caret is in the first word", () => {
  assert.deepEqual(tokenAt("/mo", 3), { kind: "/", start: 0, end: 3, query: "mo" });
  assert.deepEqual(tokenAt("/model x", 2), { kind: "/", start: 0, end: 6, query: "m" });
  assert.deepEqual(tokenAt("/", 1), { kind: "/", start: 0, end: 1, query: "" });
  assert.equal(tokenAt("/model x", 8), null);
  assert.equal(tokenAt("/model x", 0), null);
  assert.equal(tokenAt(" /model", 7), null);
  assert.equal(tokenAt("see /model", 10), null);
});

test("at sign at the start or after whitespace", () => {
  assert.deepEqual(tokenAt("@src", 4), { kind: "@", start: 0, end: 4, query: "src" });
  assert.deepEqual(tokenAt("look at @ui/sr please", 14), { kind: "@", start: 8, end: 14, query: "ui/sr" });
  assert.deepEqual(tokenAt("look\n@", 6), { kind: "@", start: 5, end: 6, query: "" });
  // The token runs to the end of the word, past the caret.
  assert.deepEqual(tokenAt("@src/main.go x", 4), { kind: "@", start: 0, end: 12, query: "src" });
  assert.equal(tokenAt("mail me@host", 12), null);
  assert.equal(tokenAt("@src x", 6), null);
  // A slash message can still mention files.
  assert.deepEqual(tokenAt("/review @a", 10), { kind: "@", start: 8, end: 10, query: "a" });
});

test("quoted file mentions keep their spaces", () => {
  assert.deepEqual(tokenAt('@"my fi', 7), { kind: "@", start: 0, end: 7, query: "my fi" });
  assert.deepEqual(tokenAt('x @"my file.txt" y', 8), { kind: "@", start: 2, end: 16, query: "my f" });
  assert.equal(tokenAt('@"my file.txt" y', 16), null);
});

test("insert replaces the token and leaves the caret after one space", () => {
  assert.deepEqual(applyInsert("/mo", tokenAt("/mo", 3)!, "/model"), { text: "/model ", caret: 7 });
  const t = "fix @sr now";
  assert.deepEqual(applyInsert(t, tokenAt(t, 7)!, "@src/main.go"), { text: "fix @src/main.go now", caret: 17 });
  const q = 'x @"my f';
  assert.deepEqual(applyInsert(q, tokenAt(q, q.length)!, formatFile("my file.txt")), { text: 'x @"my file.txt" ', caret: 17 });
});

test("file mentions: folders end with a slash, spaces are quoted", () => {
  assert.equal(formatFile("src/main.go"), "@src/main.go");
  assert.equal(formatFile("src", true), "@src/");
  assert.equal(formatFile("My Docs", true), '@"My Docs/"');
});

test("commands: name prefix first, then contained", () => {
  const list = [{ name: "clear" }, { name: "compact" }, { name: "git:commit" }, { name: "model" }];
  assert.deepEqual(rankCommands(list, "c").map((c) => c.name), ["clear", "compact", "git:commit"]);
  assert.deepEqual(rankCommands(list, "COM").map((c) => c.name), ["compact", "git:commit"]);
  assert.equal(rankCommands(list, "").length, 4);
  assert.equal(rankCommands(list, "", 2).length, 2);
});
