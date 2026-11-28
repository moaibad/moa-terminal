import { test } from "node:test";
import assert from "node:assert/strict";
import { diffCounts, diffRows } from "../src/modules/chat/diffrows.ts";
import { imageAllowed, opensInBrowser } from "../src/modules/chat/links.ts";
import { Lru } from "../src/modules/chat/lru.ts";
import { readableInput, splitTruncated } from "../src/modules/chat/toolinput.ts";
import { when } from "../src/modules/chat/when.ts";

test("hunks get line numbers; hunks with start 0 don't", () => {
  const rows = diffRows({ file: "a.go", old: "", new: "", hunks: [{ oldStart: 10, newStart: 12, lines: [" ctx", "-old", "+new", "+more", " end"] }, { oldStart: 0, newStart: 0, lines: ["-x", "+y"] }] });
  assert.deepEqual(rows.slice(0, 5), [
    { kind: "ctx", text: "ctx", old: 10, new: 12 },
    { kind: "del", text: "old", old: 11 },
    { kind: "add", text: "new", new: 13 },
    { kind: "add", text: "more", new: 14 },
    { kind: "ctx", text: "end", old: 12, new: 15 },
  ]);
  assert.equal(rows[5].kind, "gap");
  assert.deepEqual(rows[6], { kind: "del", text: "x", old: undefined });
  assert.deepEqual(diffCounts(rows), { add: 3, del: 2 });
});

test("without hunks the old text is removed and the new added", () => {
  const rows = diffRows({ file: "a", old: "a\nb", new: "c" });
  assert.deepEqual(rows.map((r) => r.kind + r.text), ["dela", "delb", "addc"]);
  assert.deepEqual(diffRows({ file: "a", old: "", new: "n" }).map((r) => r.kind), ["add"]);
});

test("only web and mail links open; only embedded images show", () => {
  assert.ok(opensInBrowser("https://example.com/x"));
  assert.ok(opensInBrowser("mailto:a@example.com"));
  assert.ok(!opensInBrowser("core/x.go"));
  assert.ok(!opensInBrowser("file:///C:/x.go"));
  assert.ok(!opensInBrowser("javascript:alert(1)"));
  assert.ok(imageAllowed("data:image/png;base64,AAAA"));
  assert.ok(!imageAllowed("https://example.com/a.png"));
  assert.ok(!imageAllowed("data:image/svg+xml;base64,AAAA"));
});

test("lru evicts the least recently used", () => {
  const c = new Lru<string, number>(2);
  c.set("a", 1);
  c.set("b", 2);
  c.get("a");
  c.set("c", 3);
  assert.equal(c.get("b"), undefined);
  assert.equal(c.get("a"), 1);
  assert.equal(c.size, 2);
  c.delete("a");
  assert.equal(c.get("a"), undefined);
});

test("tool input shows real line breaks", () => {
  assert.equal(readableInput('{"command":"ls","script":"a\\nb"}'), "command: ls\nscript:\n  a\n  b");
  assert.equal(readableInput('{"n":1,"o":{"k":true}}'), 'n: 1\no: {\n  "k": true\n}');
  // Cut off by the daemon: no longer JSON, escapes undone as text.
  assert.equal(readableInput('{"content":"x\\ny\\"z'), '{"content":"x\ny"z');
  assert.equal(readableInput("plain command"), "plain command");
  assert.equal(readableInput("[1,2]"), "[1,2]");
});

test("the daemon's truncation marker becomes a note", () => {
  assert.deepEqual(splitTruncated("abc\n… (truncated)"), { text: "abc", truncated: true });
  assert.deepEqual(splitTruncated("abc"), { text: "abc", truncated: false });
});

test("a message time is the clock today, a date otherwise", () => {
  const now = new Date("2026-11-28T15:00:00");
  assert.equal(when(undefined, now), "");
  assert.equal(when("not a time", now), "");
  assert.ok(!/2026/.test(when("2026-11-28T09:30:00", now)));
  assert.ok(/2026/.test(when("2026-10-01T09:30:00", now)));
});
