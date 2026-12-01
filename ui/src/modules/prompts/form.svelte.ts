import type { Prompt, PromptQuestion } from "../../core/types";
import { answerOf, blankForm, complete, keepText, pickOption, typeText, type Form } from "./formsteps";
import { answer } from "./store.svelte";

// A form the agent asks (Prompt.questions) is answered one question at a
// time on the card, then sent whole. The chat bar stays the only text input:
// what is typed there answers the question on screen. One form per tab,
// recognised by its prompt id, so a new one starts blank.
const forms = $state<Record<string, Form>>({});

/** The form's state for reading: a blank one until the user touches it. */
export function formOf(id: string, prompt: Prompt): Form {
  const f = forms[id];
  return f && f.promptId === prompt.id ? f : blankForm(prompt);
}

function edit(id: string, prompt: Prompt): Form {
  if (forms[id]?.promptId !== prompt.id) forms[id] = blankForm(prompt);
  return forms[id];
}

export function isForm(prompt: Prompt | undefined): prompt is Prompt & { questions: PromptQuestion[] } {
  return !!prompt?.questions?.length;
}

export function currentQuestion(id: string, prompt: Prompt): PromptQuestion | undefined {
  return prompt.questions?.[formOf(id, prompt).step];
}

export function goTo(id: string, prompt: Prompt, step: number) {
  if (step >= 0 && step < (prompt.questions?.length ?? 0)) edit(id, prompt).step = step;
}

export function pick(id: string, prompt: Prompt, label: string) {
  pickOption(edit(id, prompt), prompt.questions ?? [], label);
}

export function typeAnswer(id: string, prompt: Prompt, text: string) {
  typeText(edit(id, prompt), prompt.questions ?? [], text);
}

/** The same answer, without moving on: the field only lost focus. */
export function keepAnswer(id: string, prompt: Prompt, text: string) {
  keepText(edit(id, prompt), prompt.questions ?? [], text);
}

export function clearTyped(id: string, prompt: Prompt, i: number) {
  edit(id, prompt).texts[i] = "";
}

export function ready(id: string, prompt: Prompt): boolean {
  return complete(formOf(id, prompt), prompt.questions ?? []);
}

export async function submit(id: string, prompt: Prompt): Promise<boolean> {
  const f = formOf(id, prompt);
  const qs = prompt.questions ?? [];
  if (!complete(f, qs)) return false;
  // The form stays as it is until the agent takes the answer and the card
  // goes; a refused one can then be corrected and sent again.
  return answer(id, prompt, "", "", qs.map((_, i) => answerOf(f, i)));
}

export { answerOf };
