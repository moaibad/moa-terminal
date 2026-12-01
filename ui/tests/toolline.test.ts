import { test } from "node:test";
import assert from "node:assert/strict";
import { detailFromTitle, doneVerb, nowLabel, nowVerb, program, runSummary, shortPath, toolDetail, toolKind, toolLook, workLine } from "../src/modules/chat/toolline.ts";
import type { ToolBlock } from "../src/core/types.ts";

const t = (name: string, over: Partial<ToolBlock> = {}): ToolBlock => ({ id: "x", name, title: name, status: "done", ...over });
const bash = (cmd: string): ToolBlock => t("Bash", { detail: cmd });
const elapsed = (ms: number) => `${Math.round(ms / 1000)}s`;

test("a shell line's program is the first step that does something", () => {
  assert.equal(program("npm test"), "npm");
  assert.equal(program("cd ui && npm run check"), "npm");
  assert.equal(program("pwd; ls -la"), "ls");
  assert.equal(program("GOOS=windows go vet ./..."), "go");
  assert.equal(program("/usr/bin/rg --files"), "rg");
  assert.equal(program("git grep -n foo"), "git grep");
  assert.equal(program("git status"), "git");
  // Nothing but housekeeping: the first word still names it.
  assert.equal(program("cd /tmp"), "cd");
  assert.equal(program(""), "");
});

test("a shell command is read by what it does, not by being a command", () => {
  assert.equal(toolKind(bash("cat main.go")), "read");
  assert.equal(toolKind(bash("rg -n TODO")), "search");
  assert.equal(toolKind(bash("git grep -n TODO")), "search");
  assert.equal(toolKind(bash("ls ui/src")), "list");
  assert.equal(toolKind(bash("npm test")), "run");
  assert.equal(toolLook(bash("cat main.go")).verb, "Read");
  assert.equal(toolLook(bash("git status")).verb, "Git");
  assert.equal(toolLook(bash("npm test")).icon, "terminal");
});

test("tool kinds and looks by name", () => {
  assert.equal(toolKind(t("Read")), "read");
  assert.equal(toolKind(t("MultiEdit")), "edit");
  assert.equal(toolKind(t("WebSearch")), "search");
  assert.equal(toolKind(t("LS")), "list");
  assert.equal(toolKind(t("TodoWrite")), "other");
  assert.equal(toolLook(t("Write")).verb, "Write");
  assert.equal(toolLook(t("Task")).icon, "bot");
  assert.equal(toolLook(t("mcp__Figma__get_design")).verb, "get_design");
  // An unknown tool keeps its own name.
  assert.equal(toolLook(t("Whatever")).verb, "Whatever");
});

test("verbs take the tense of the row", () => {
  assert.equal(doneVerb("Edit"), "Edited");
  assert.equal(doneVerb("Run"), "Ran");
  assert.equal(doneVerb("Read"), "Read");
  assert.equal(nowVerb("Edit"), "Editing");
  assert.equal(nowVerb("Web"), "Looking up");
  // An MCP tool's own name has no tense to take.
  assert.equal(nowVerb("get_design"), "get_design");
});

test("a path reads from the session's folder, or by its name", () => {
  assert.deepEqual(shortPath("/home/me/app/ui/src/a.ts", "/home/me/app"), { text: "ui/src/a.ts", dim: "" });
  // A trailing separator on the folder is not a different folder.
  assert.deepEqual(shortPath("/home/me/app/a.ts", "/home/me/app/"), { text: "a.ts", dim: "" });
  assert.deepEqual(shortPath("/etc/hosts", "/home/me/app"), { text: "hosts", dim: "/etc" });
  assert.deepEqual(shortPath("a.ts", "/home/me/app"), { text: "a.ts", dim: "" });
  assert.deepEqual(shortPath("C:\\Users\\me\\app\\ui\\a.ts", "C:\\Users\\me\\app"), { text: "ui\\a.ts", dim: "" });
});

test("the detail is the path a provider sent, else the one hidden in its title", () => {
  assert.deepEqual(toolDetail(t("Read", { detail: "/app/ui/a.ts" }), "/app"), { text: "ui/a.ts", dim: "" });
  // agy sends no detail of its own: the title carries it.
  assert.deepEqual(toolDetail(t("Read", { title: "Reading /app/ui/a.ts" }), "/app"), { text: "ui/a.ts", dim: "" });
  assert.deepEqual(toolDetail(t("Grep", { title: 'Searching "TODO"' })), { text: "TODO", dim: "" });
  // A command keeps its spaces; a URL keeps its slashes.
  assert.deepEqual(toolDetail(bash("npm run check")), { text: "npm run check", dim: "" });
  assert.deepEqual(toolDetail(t("WebFetch", { detail: "https://example.com/a/b" })), { text: "https://example.com/a/b", dim: "" });
  assert.deepEqual(toolDetail(t("Whatever", { title: "Whatever" })), { text: "", dim: "" });
  assert.equal(detailFromTitle("Something else entirely"), "");
});

test("a run of calls sums up in words", () => {
  assert.equal(runSummary([t("Read"), t("Read"), t("Read")]), "Read 3 files");
  assert.equal(runSummary([t("Read"), t("Grep")]), "Read 1 file, searched once");
  assert.equal(runSummary([t("Grep"), t("Glob"), bash("npm test")]), "Searched 2 times, ran 1 command");
  assert.equal(runSummary([t("Edit"), t("Edit"), t("LS"), t("TodoWrite")]), "Listed 1 folder, edited 2 files, used 1 tool");
});

test("a finished turn's work folds into one line", () => {
  const edit = (file: string): ToolBlock => t("Edit", { id: file, diff: { file, old: "a\nb", new: "c" } });
  const line = workLine([edit("a.ts"), edit("b.ts"), t("Read")], 134_000, elapsed);
  assert.equal(line.label, "Worked for 134s");
  assert.equal(line.note, "· 3 tools · 2 files edited");
  assert.equal(line.failed, 0);
  // The same file edited twice is one file.
  assert.equal(workLine([edit("a.ts"), edit("a.ts")], undefined, elapsed).note, "· 2 tools · 1 file edited");
  assert.equal(workLine([edit("a.ts")], undefined, elapsed).label, "Worked");
  const bad = workLine([t("Read"), t("Read", { status: "error" })], 1000, elapsed);
  assert.equal(bad.note, "· 2 tools · 1 failed");
  assert.equal(bad.failed, 1);
  assert.equal(workLine([], undefined, elapsed).note, "");
});

test("the activity line names what the agent is at", () => {
  assert.equal(nowLabel(t("Edit", { detail: "/app/ui/a.ts" }), "/app"), "Editing ui/a.ts");
  assert.equal(nowLabel(bash("npm test")), "Running npm test");
  // Without a detail, the provider's own title stands.
  assert.equal(nowLabel(t("Bash", { title: "Running the unit tests" })), "Running the unit tests");
});
