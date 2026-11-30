import type { Prompt, PromptQuestion } from "../../core/types";

// How a form the agent asks (Prompt.questions) is filled in, one question
// at a time: plain functions on a Form, kept by form.svelte.ts.
export interface Form {
  promptId: string;
  step: number;
  picks: string[][]; // per question, the labels of the options picked
  texts: string[]; // per question, the typed answer
}

export function blankForm(prompt: Prompt): Form {
  const n = prompt.questions?.length ?? 0;
  return { promptId: prompt.id, step: 0, picks: Array.from({ length: n }, () => []), texts: Array(n).fill("") };
}

/** What question `i` is answered with: its picks, then any typed answer. */
export function answerOf(f: Form, i: number): string[] {
  const t = f.texts[i]?.trim();
  return t ? [...(f.picks[i] ?? []), t] : [...(f.picks[i] ?? [])];
}

export function complete(f: Form, questions: PromptQuestion[]): boolean {
  return questions.every((_, i) => answerOf(f, i).length > 0);
}

// After a question is answered, the next unanswered one; the last stays,
// so the whole form can be looked over before it is sent.
function advance(f: Form, n: number) {
  for (let i = f.step + 1; i < n; i++) {
    if (!answerOf(f, i).length) return void (f.step = i);
  }
  if (f.step < n - 1) f.step++;
}

/** A click on an option: one pick replaces the last and moves on; with
 *  several allowed, it toggles. */
export function pickOption(f: Form, questions: PromptQuestion[], label: string) {
  const q = questions[f.step];
  if (!q) return;
  if (q.multiple) {
    const at = f.picks[f.step].indexOf(label);
    if (at >= 0) f.picks[f.step].splice(at, 1);
    else f.picks[f.step].push(label);
    return;
  }
  f.picks[f.step] = [label];
  f.texts[f.step] = "";
  advance(f, questions.length);
}

/** Text from the chat bar: the answer to the question on screen. With one
 *  pick allowed it replaces the pick and moves on; with several it is one
 *  more answer beside them. */
export function typeText(f: Form, questions: PromptQuestion[], text: string) {
  const q = questions[f.step];
  if (!q?.allowText) return;
  f.texts[f.step] = text;
  if (q.multiple) return;
  f.picks[f.step] = [];
  advance(f, questions.length);
}
