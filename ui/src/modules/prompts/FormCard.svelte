<script lang="ts">
  // A form the agent asks (several questions, or one taking several picks):
  // one question at a time, with a step for each, sent whole at the end.
  // Its chips, rows and write-in box are the shared ones, so a form looks
  // the same here as on a form moa can only read off the agent's screen.
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import OptionRow from "./OptionRow.svelte";
  import Steps from "./Steps.svelte";
  import WriteIn from "./WriteIn.svelte";
  import type { Prompt, PromptQuestion } from "../../core/types";
  import { answerOf, clearTyped, formOf, goTo, keepAnswer, pick, ready as formReady, submit, typeAnswer } from "./form.svelte";
  import { prompts } from "./store.svelte";

  let { sessionId, agentName, prompt }: { sessionId: string; agentName: string; prompt: Prompt & { questions: PromptQuestion[] } } = $props();

  const f = $derived(formOf(sessionId, prompt));
  const qs = $derived(prompt.questions);
  const q = $derived(qs[f.step]);
  const last = $derived(f.step === qs.length - 1);
  const p = $derived(prompts[sessionId]);
  const sending = $derived(p?.answering === prompt.id);
  const ready = $derived(formReady(sessionId, prompt));
  const typed = $derived(f.texts[f.step]?.trim() ?? "");

  // A question that takes a typed answer gets its own box here. It used to
  // be the chat bar's job, which left the card looking like options only:
  // the "type your own" option the agent lists then read as one more tick.
  // The draft is local because typeAnswer moves to the next question, which
  // must not happen on every keystroke.
  let draft = $state("");
  const where = $derived(`${prompt.id}:${f.step}`);
  $effect(() => {
    void where;
    draft = "";
  });

  // Enter is done with the answer, so the form moves on; a blur is only the
  // click on Next or Submit taking the focus, and that click moves by itself.
  function keep(done: boolean) {
    const t = draft.trim();
    if (!t) return;
    if (done) typeAnswer(sessionId, prompt, t);
    else keepAnswer(sessionId, prompt, t);
  }
</script>

<div class="card moa-pop">
  <div class="head">
    <span class="title">{q.title}</span>
    <span class="faint nowrap">{agentName} is asking</span>
  </div>
  {#if qs.length > 1}
    <Steps
      labels={qs.map((s, i) => s.header || `Question ${i + 1}`)}
      at={f.step + 1}
      done={qs.map((_, i) => answerOf(f, i).length > 0)}
      busy={sending}
      canGo={() => true}
      ongo={(i) => goTo(sessionId, prompt, i)}
    />
  {/if}
  <div class="options" role={q.multiple ? "group" : "radiogroup"}>
    {#each q.options as o, i (o.id)}
      <OptionRow
        label={o.label}
        hint={o.hint ?? ""}
        mark={q.multiple ? "check" : "number"}
        index={i}
        on={f.picks[f.step]?.includes(o.label)}
        role={q.multiple ? "checkbox" : "radio"}
        disabled={sending}
        onclick={() => pick(sessionId, prompt, o.label)}
      />
    {/each}
  </div>
  {#if typed}
    <div class="typed">
      <span class="faint">Your answer</span>
      <span class="said">{typed}</span>
      <button class="ghost x" title="Clear the typed answer" disabled={sending} onclick={() => clearTyped(sessionId, prompt, f.step)}><Icon name="x" size={12} /></button>
    </div>
  {:else if q.allowText}
    <WriteIn bind:value={draft} disabled={sending} onsend={() => keep(true)} onleave={() => keep(false)} />
  {/if}
  <div class="foot">
    <span class="faint small">
      {q.multiple ? "Pick any that apply" : "Pick one"}{q.allowText ? ", or type your own." : "."}
    </span>
    <span class="acts">
      {#if f.step > 0}<button class="ghost" disabled={sending} onclick={() => goTo(sessionId, prompt, f.step - 1)}>Back</button>{/if}
      {#if !last}
        <button disabled={sending || !answerOf(f, f.step).length} onclick={() => goTo(sessionId, prompt, f.step + 1)}>Next</button>
      {:else}
        <button class="primary" disabled={sending || !ready} title={ready ? "" : "Answer every question first"} onclick={() => void submit(sessionId, prompt)}>
          {#if sending}<Spinner size={12} />{/if} Submit
        </button>
      {/if}
    </span>
  </div>
  {#if p?.error}<div class="err">{p.error}</div>{/if}
</div>

<style>
  /* The same surface and rows as AskCard's: a menu floating over the chat. */
  .card { border: 1px solid var(--pop-border); border-radius: var(--pop-radius); padding: 10px var(--menu-pad) var(--menu-pad); display: flex; flex-direction: column; gap: 6px; }
  .head { display: flex; justify-content: space-between; align-items: baseline; gap: 8px; padding: 0 6px; }
  .title { font-weight: 600; }
  .nowrap { white-space: nowrap; }
  .options { display: flex; flex-direction: column; gap: 2px; }
  .typed { display: flex; align-items: center; gap: 8px; margin: 0 6px; padding: 6px 8px; border-radius: var(--menu-item-radius); background: var(--accent-bg); border: 1px solid var(--border-strong); font-size: 13px; }
  .typed .faint { font-size: 12px; }
  .said { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .x { display: flex; align-items: center; justify-content: center; padding: 3px; }
  .foot { display: flex; justify-content: space-between; align-items: center; gap: 8px; padding: 2px 6px 0; }
  .small { font-size: 12px; }
  .acts { display: flex; gap: 6px; align-items: center; }
  .acts button { display: inline-flex; align-items: center; gap: 6px; padding: 4px 12px; }
  .err { color: var(--danger); font-size: 12px; padding: 0 6px; }
</style>
