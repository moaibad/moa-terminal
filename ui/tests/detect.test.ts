import { test } from "node:test";
import assert from "node:assert/strict";
import { looksLikePrompt } from "../src/modules/prompts/detect.ts";

// Bottom lines of a busy agy, as it really draws them.
test("agy's busy footer is not a prompt", () => {
  const busy = [
    "> buat md file untuk testisinya hello from antigravity",
    "● Ran (Get-ChildItem -Path \"D:\\Code\\test-moa\")",
    "● Edited 1 file (test.md)",
    "⣾ Reading file...",
    ">",
    "esc to cancel                                         auto · Gemini 4 Hydrogen · high",
  ];
  assert.equal(looksLikePrompt(busy), false);
});

test("agy's idle footer is not a prompt", () => {
  assert.equal(looksLikePrompt([">", "? for shortcuts            auto · Gemini 4 Hydrogen · high"]), false);
});

test("agy's folder trust dialog is a prompt", () => {
  const trust = [
    "Do you trust the contents of this project?",
    "> Yes, I trust this folder",
    "  No, exit",
    "↑/↓ Navigate · enter Confirm",
  ];
  assert.equal(looksLikePrompt(trust), true);
});

test("claude's dialogs are prompts", () => {
  assert.equal(looksLikePrompt(["❯ 1. Yes", "  2. No", "Enter to confirm · Esc to cancel"]), true);
  assert.equal(looksLikePrompt(["Do you want to proceed?", "❯ 1. Yes"]), true);
});
