import { test } from "node:test";
import assert from "node:assert/strict";
import { answerOf, blankForm, complete, keepText, pickOption, typeText } from "../src/modules/prompts/formsteps.ts";
import type { Prompt } from "../src/core/types";

const opts = (...labels: string[]) => labels.map((label, i) => ({ id: String(i), label }));
const prompt: Prompt = {
  id: "q:1", sessionId: "t", kind: "question", title: "Size?", options: [], allowText: false,
  questions: [
    { header: "Size", title: "Size?", options: opts("S", "M"), allowText: false },
    { header: "Toppings", title: "Toppings?", options: opts("Cheese", "Ham"), multiple: true, allowText: true },
    { header: "Name", title: "Name?", options: opts("Ann"), allowText: true },
  ],
};
const qs = prompt.questions!;

test("one pick moves on to the next unanswered question", () => {
  const f = blankForm(prompt);
  pickOption(f, qs, "M");
  assert.deepEqual(f.picks[0], ["M"]);
  assert.equal(f.step, 1);
});

test("several picks toggle and stay on the question", () => {
  const f = blankForm(prompt);
  f.step = 1;
  pickOption(f, qs, "Cheese");
  pickOption(f, qs, "Ham");
  pickOption(f, qs, "Cheese");
  assert.deepEqual(f.picks[1], ["Ham"]);
  assert.equal(f.step, 1);
});

test("typed text answers the question on screen", () => {
  const f = blankForm(prompt);
  typeText(f, qs, "XL"); // the first question takes only its options
  assert.deepEqual(answerOf(f, 0), []);
  f.step = 2;
  pickOption(f, qs, "Ann");
  typeText(f, qs, "Bo"); // one pick: the typed answer replaces it
  assert.deepEqual(answerOf(f, 2), ["Bo"]);
  f.step = 1;
  pickOption(f, qs, "Ham");
  typeText(f, qs, "Olives"); // several: it is one more
  assert.deepEqual(answerOf(f, 1), ["Ham", "Olives"]);
});

test("the form is complete only when every question has an answer", () => {
  const f = blankForm(prompt);
  pickOption(f, qs, "S");
  pickOption(f, qs, "Cheese");
  assert.equal(complete(f, qs), false);
  f.step = 2;
  pickOption(f, qs, "Ann");
  assert.equal(complete(f, qs), true);
  assert.equal(f.step, 2, "the last question stays for a look before sending");
});

test("an answered question is skipped when moving on", () => {
  const f = blankForm(prompt);
  f.picks[1] = ["Ham"];
  pickOption(f, qs, "S");
  assert.equal(f.step, 2);
});

test("a field that only lost focus keeps its answer without moving on", () => {
  const two: Prompt = {
    id: "q:2", sessionId: "t", kind: "question", title: "Name?", options: [], allowText: false,
    questions: [
      { header: "Name", title: "Name?", options: opts("Ann"), allowText: true },
      { header: "Size", title: "Size?", options: opts("S", "M"), allowText: false },
    ],
  };
  const qs2 = two.questions!;

  const blurred = blankForm(two);
  keepText(blurred, qs2, "Bo");
  assert.deepEqual(answerOf(blurred, 0), ["Bo"]);
  assert.equal(blurred.step, 0, "Next does its own moving; both would skip a question");

  // Enter is done with the answer, so the form moves on by itself.
  const entered = blankForm(two);
  typeText(entered, qs2, "Bo");
  assert.deepEqual(answerOf(entered, 0), ["Bo"]);
  assert.equal(entered.step, 1);
});
