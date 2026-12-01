import { test } from "node:test";
import assert from "node:assert/strict";
import { inputBoxShown, looksLikePrompt } from "../src/modules/prompts/detect.ts";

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

test("claude's /model menu (Enter to save) is a prompt", () => {
  const menu = ["    5.  Haiku 5.5   Fastest for quick answers", "    ▸   More models", "  ● High effort ←/→ to adjust", "  s to use this session only · Enter to save · Esc to cancel"];
  assert.equal(looksLikePrompt(menu), true);
  assert.equal(looksLikePrompt(["❯ Try \"write a test\"", "  Opus 5.5 · 5h 48%", "  ⏵⏵ auto mode on (shift+tab to cycle)"]), false);
});

test("claude's panels (/usage, /status, /config) are prompts", () => {
  for (const footer of [
    "  ←/→ to switch · f to fix 1 of 4 · d to show day · w to show week · Esc to close",
    "  ←/→ to switch · Esc to close",
    "  ↓ to navigate · ↑ to switch tabs · Esc to go back",
  ]) {
    assert.equal(looksLikePrompt(["  Usage by model:", footer]), true, footer);
  }
  assert.equal(looksLikePrompt(["❯ ", "  Opus 5.5 · context 7%", "  ⏵⏵ auto mode on (shift+tab to cycle) · ← for agents"]), false);
});

test("claude's input box means nothing waits, whatever its answer says", async () => {
  const { inputBoxShown } = await import("../src/modules/prompts/detect.ts");
  const rule = "─".repeat(95);
  const idle = ["Press Enter to run the script, or return to the menu.", rule, "❯ ", rule, "  Opus 5.5 · context 7%", "  ⏵⏵ auto mode on (shift+tab to cycle)"];
  assert.equal(inputBoxShown(idle), true);
  assert.equal(inputBoxShown(["  ❯ 1. Yes", "    2. No", "  Enter to confirm · Esc to cancel"]), false);
  assert.equal(inputBoxShown(["  Usage by model:", "  ←/→ to switch · Esc to close"]), false);
});

test("'return to' in plain English is not a menu", () => {
  assert.equal(looksLikePrompt(["You can return to the previous step later."]), false);
  assert.equal(looksLikePrompt(["Press return to continue"]), true);
});

// claude's "Review your answers", as it draws it in a tall terminal: the
// menu sits well above the frame's bottom, with blank rows between.
const review = [
  "────────────────────────────────────────────────",
  "←  ⊠ Buah  ✔ Submit  →",
  "",
  "Review your answers",
  "",
  " ● Pilih buah",
  "   → Mangga, Durian",
  "",
  "❯ 1. Submit answers",
  "  2. Cancel",
  "",
  "",
  "",
  "",
  "",
  "──────────────────────────────── Claude Code ─",
];

test("the bottom lines are the ones with something on them", () => {
  // Counted raw, the window holds nothing but the frame's padding, and the
  // card fell back to "waiting for you" over a menu moa could read.
  assert.equal(looksLikePrompt(review.slice(-6)), false);
  assert.equal(looksLikePrompt(review.filter((l) => l.trim() !== "").slice(-6)), true);
});

test("a review screen is not claude's input box", () => {
  assert.equal(inputBoxShown(review), false);
});
