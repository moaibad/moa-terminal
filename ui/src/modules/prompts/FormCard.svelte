<script lang="ts">
  // A form the agent asks (several questions, or one taking several picks):
  // one question at a time, with a step for each, sent whole at the end.
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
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
    <span class="faint nowrap">{agentName} is asking{qs.length > 1 ? ` · ${f.step + 1} of ${qs.length}` : ""}</span>
  </div>
  {#if qs.length > 1}
    <div class="steps" role="tablist">
      {#each qs as s, i (i)}
        {@const done = answerOf(f, i).length > 0}
        <button class="step" class:on={i === f.step} class:done role="tab" aria-selected={i === f.step} disabled={sending} onclick={() => goTo(sessionId, prompt, i)}>
          {#if done}<Icon name="check" size={11} />{/if}
          {s.header || `Question ${i + 1}`}
        </button>
      {/each}
    </div>
  {/if}
  <div class="options" role={q.multiple ? "group" : "radiogroup"}>
    {#each q.options as o, i (o.id)}
      {@const chosen = f.picks[f.step]?.includes(o.label)}
      <button class="opt" class:chosen role={q.multiple ? "checkbox" : "radio"} aria-checked={chosen} disabled={sending} onclick={() => pick(sessionId, prompt, o.label)}>
        <span class="num">
          {#if q.multiple}{#if chosen}<Icon name="check" size={12} />{/if}{:else}{i + 1}{/if}
        </span>
        <span class="label">{o.label}</span>
        {#if o.hint}<span class="faint hint">{o.hint}</span>{/if}
      </button>
    {/each}
  </div>
  {#if typed}
    <div class="typed">
      <span class="faint">Your answer</span>
      <span class="said">{typed}</span>
      <button class="ghost x" title="Clear the typed answer" disabled={sending} onclick={() => clearTyped(sessionId, prompt, f.step)}><Icon name="x" size={12} /></button>
    </div>
  {:else if q.allowText}
    <div class="writein">
      <Icon name="pencil" size={13} />
      <input
        class="said"
        placeholder="Or type your own answer, then Enter"
        bind:value={draft}
        disabled={sending}
        onblur={() => keep(false)}
        onkeydown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            keep(true);
          }
        }}
      />
    </div>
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
  .steps { display: flex; flex-wrap: wrap; gap: 4px; padding: 0 6px 2px; }
  .step { display: inline-flex; align-items: center; gap: 4px; font-size: 12px; padding: 2px 10px; border-radius: 999px; border: 1px solid var(--border); background: transparent; color: var(--text-3); transition: background 0.12s, color 0.12s, border-color 0.12s; }
  .step:hover:not(:disabled) { background: var(--bg-3); color: var(--text); }
  .step.done { color: var(--text-2); }
  .step.on { background: var(--accent-bg); border-color: var(--border-strong); color: var(--text); }
  .options { display: flex; flex-direction: column; gap: 2px; }
  /* Scoped, these beat the global button:hover; so hover and press are
     spelled out here or a row gives no feedback at all. */
  .opt { display: flex; gap: 10px; align-items: center; text-align: left; background: transparent; border: 1px solid transparent; border-radius: var(--menu-item-radius); padding: 7px 8px; color: var(--text); transition: background 0.12s, border-color 0.12s, transform 0.06s; }
  .opt:hover:not(:disabled), .opt:focus-visible { background: var(--bg-3); outline: none; }
  .opt:active:not(:disabled) { background: var(--accent-bg); transform: scale(0.992); }
  .opt:focus-visible { border-color: var(--border-strong); }
  .opt:disabled { opacity: 0.5; cursor: default; }
  .opt.chosen { background: var(--accent-bg); border-color: var(--border-strong); }
  .num { flex: none; display: inline-grid; place-items: center; width: 20px; height: 20px; border: 1px solid var(--border-strong); border-radius: 6px; font-size: 11px; color: var(--text-3); font-variant-numeric: tabular-nums; transition: color 0.12s, border-color 0.12s, background 0.12s; }
  .opt:hover:not(:disabled) .num { color: var(--text); border-color: var(--text-3); }
  .opt.chosen .num { background: var(--primary-bg); border-color: var(--primary-border); color: var(--primary-fg); }
  .label { font-weight: 500; }
  .hint { margin-left: auto; font-size: 12px; text-align: right; }
  .writein { display: flex; align-items: center; gap: 8px; margin: 0 6px; color: var(--text-3); }
  .writein .said { padding: 6px 9px; color: var(--text); background: var(--term-bg); border: 1px solid var(--border-strong); border-radius: var(--menu-item-radius); }
  .writein .said:focus { outline: none; border-color: var(--accent); }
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
