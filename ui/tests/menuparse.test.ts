// Run: npm --prefix ui test (node's built-in runner, no dependencies).
import { test } from "node:test";
import assert from "node:assert/strict";
import { parseMenu } from "../src/modules/prompts/menuparse.ts";

test("claude folder trust (No selected first)", () => {
  const m = parseMenu([
    "Quick safety check: Is this a project you created or one you trust? (Like your own code)",
    "Security guide",
    "",
    "❯ No, exit",
    "  Yes, I trust this folder",
    "",
    "Enter to confirm · Esc to cancel",
  ]);
  assert.deepEqual(m?.options, ["No, exit", "Yes, I trust this folder"]);
  assert.equal(m?.cursor, 0);
  assert.match(m!.title, /trust\?/);
});

test("agy trust with > marker", () => {
  const m = parseMenu(["Do you trust the contents of this project?", "> Yes, I trust this folder", "  No, exit", "↑/↓ Navigate · enter Confirm"]);
  assert.deepEqual(m?.options, ["Yes, I trust this folder", "No, exit"]);
  assert.equal(m?.title, "Do you trust the contents of this project?");
});

test("numbered options with descriptions, cursor below the top", () => {
  const m = parseMenu(["Pick a language", "", "  1. Go", "     The Go language", "❯ 2. Rust", "     The Rust language", "  3. Type something."]);
  assert.deepEqual(m?.options, ["Go", "Rust", "Type something."]);
  assert.equal(m?.cursor, 1);
});

test("boxed permission dialog", () => {
  const m = parseMenu(["│ Do you want to proceed?        │", "│ ❯ 1. Yes                       │", "│   2. No, and tell Claude what  │"]);
  assert.deepEqual(m?.options, ["Yes", "No, and tell Claude what"]);
});

test("claude's idle input prompt is not a menu", () => {
  assert.equal(parseMenu(["──────────", "❯ ", "──────────", "  Opus 5.5 · context 5%"]), null);
  assert.equal(parseMenu(["❯ fix the login bug"]), null);
});
