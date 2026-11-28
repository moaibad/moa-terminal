import { test } from "node:test";
import assert from "node:assert/strict";
import { chatItems, formatStats, formatTokens, groupTitle, lastEditKey, segments, turnStats, turnText } from "../src/modules/chat/turns.ts";
import type { Block, Message } from "../src/core/types.ts";

const tool = (id: string, status = "done", diff = false): Block => ({ kind: "tool", tool: { id, name: "Read", title: `t ${id}`, status: status as never, diff: diff ? { file: "a", old: "", new: "x" } : undefined } });
const text = (t: string): Block => ({ kind: "text", text: t });
const thought: Block = { kind: "notice", text: "Thought", level: "faint" };
const asst = (id: string, ...blocks: Block[]): Message => ({ id, role: "assistant", blocks });
const user = (id: string): Message => ({ id, role: "user", blocks: [text("hi")] });

test("consecutive assistant messages are one turn; blank ones are dropped", () => {
  const items = chatItems([user("u1"), asst("a1", text("x")), asst("a2", { kind: "thinking", text: " " }), asst("a3", tool("t1")), { id: "n", role: "system", blocks: [{ kind: "notice", text: "Interrupted" }] }, asst("a4", text("y"))]);
  assert.deepEqual(
    items.map((i) => [i.kind, i.key, i.kind === "turn" ? i.messages.map((m) => m.id).join(",") : ""]),
    [["user", "u1", ""], ["turn", "a1", "a1,a3"], ["system", "n", ""], ["turn", "a4", "a4"]],
  );
});

test("runs of tool calls group across messages; text breaks a run", () => {
  const segs = segments([asst("a1", text("Looking."), thought, tool("t1")), asst("a2", thought, tool("t2")), asst("a3", tool("t3"), thought), asst("a4", text("Found it."), tool("t4"))]);
  assert.deepEqual(
    segs.map((s) => (s.kind === "tools" ? `group(${s.tools.map((t) => t.id).join(",")}; ${s.items.length})` : s.key)),
    // The leading and trailing thoughts stay outside the group.
    ["a1:0", "a1:1", "group(t1,t2,t3; 4)", "a3:1", "a4:0", "tool:t4"],
  );
});

test("a plan or to-do list is never folded", () => {
  const todo: Block = { kind: "tool", tool: { id: "td", name: "TodoWrite", title: "todo", status: "done", todos: [{ text: "x", status: "pending" }] } };
  const segs = segments([asst("a1", tool("t1"), todo, tool("t2"), tool("t3"))]);
  assert.deepEqual(segs.map((s) => (s.kind === "tools" ? "group" : s.key)), ["tool:t1", "tool:td", "group"]);
});

test("a single tool call is not grouped", () => {
  const segs = segments([asst("a1", tool("t1"), text("done"))]);
  assert.equal(segs[0].kind, "block");
});

test("the last edit is found inside a group", () => {
  const segs = segments([asst("a1", tool("t1", "done", true), tool("t2", "done", true), tool("t3")), asst("a2", text("x"))]);
  assert.equal(lastEditKey(segs), "tool:t2");
  assert.equal(lastEditKey(segments([asst("a", text("x"))])), "");
});

test("group title says whether a tool still runs", () => {
  assert.equal(groupTitle([tool("a").tool!, tool("b").tool!]), "Ran 2 tools");
  assert.equal(groupTitle([tool("a").tool!, tool("b", "running").tool!]), "Running 2 tools");
});

test("turn stats sum over the turn's messages", () => {
  const ms: Message[] = [
    { ...asst("a1", text("x")), stats: { outputTokens: 30_000 } },
    { ...asst("a2", text("y")), stats: { outputTokens: 8_400, durationMs: 134_000, cost: 0.123 } },
  ];
  const s = turnStats(ms);
  assert.deepEqual(s, { outputTokens: 38_400, durationMs: 134_000, cost: 0.123 });
  assert.equal(formatStats(s, (ms) => `${ms / 1000}s`), "134s · 38k tokens · $0.12");
  assert.equal(formatStats({}, String), "");
  assert.equal(formatTokens(950), "950");
  assert.equal(formatTokens(1_200), "1.2k");
  assert.equal(formatTokens(2_000), "2k");
  assert.equal(formatTokens(1_500_000), "1.5M");
});

test("copying a reply takes its prose only", () => {
  assert.equal(turnText([asst("a1", text(" One. "), tool("t1")), asst("a2", text("Two."))]), "One.\n\nTwo.");
});
