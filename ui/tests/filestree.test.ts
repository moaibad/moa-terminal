import { test } from "node:test";
import assert from "node:assert/strict";
import { rows, type Opened } from "../src/modules/files/tree.ts";

const dir = (name: string, status = "") => ({ name, dir: true, status });
const file = (name: string, status = "", ignored = false) => ({ name, status, ignored });

const tree: Opened = {
  dirs: {
    "": [dir("core", "M"), dir("docs"), file("AGENTS.md", "M"), file("go.mod")],
    core: [dir("files", "M"), dir("git")],
    "core/files": [file("dir.go", "A"), file("list.go")],
    docs: [file("README.md")],
  },
  open: { "": true },
};

test("only the folders that are open contribute rows", () => {
  assert.deepEqual(rows(tree).map((r) => r.path), ["core", "docs", "AGENTS.md", "go.mod"]);

  const open = { ...tree, open: { "": true, core: true, "core/files": true } };
  assert.deepEqual(rows(open).map((r) => r.path), [
    "core", "core/files", "core/files/dir.go", "core/files/list.go", "core/git", "docs", "AGENTS.md", "go.mod",
  ]);
});

test("depth follows the nesting, and git's letter rides along", () => {
  const open = { ...tree, open: { "": true, core: true, "core/files": true } };
  const by = Object.fromEntries(rows(open).map((r) => [r.path, r]));
  assert.equal(by["core"].depth, 0);
  assert.equal(by["core/files"].depth, 1);
  assert.equal(by["core/files/dir.go"].depth, 2);
  assert.equal(by["core/files/dir.go"].status, "A");
  // A folder carries the roll-up the daemon gave it, so a change inside
  // it is visible while it is shut.
  assert.equal(by["core"].status, "M");
  assert.equal(by["core"].open, true);
  assert.equal(by["core/git"].open, false);
});

test("a folder opened before its listing arrived still shows", () => {
  const open: Opened = { dirs: { "": [dir("core")] }, open: { "": true, core: true } };
  const r = rows(open);
  assert.equal(r.length, 1);
  assert.equal(r[0].open, true);
});

test("an ignored entry is marked rather than dropped", () => {
  const t: Opened = { dirs: { "": [file("node_modules", "", true), file("main.go")] }, open: { "": true } };
  assert.deepEqual(rows(t).map((r) => r.ignored), [true, false]);
});
