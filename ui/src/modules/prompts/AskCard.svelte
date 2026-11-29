<script lang="ts">
  // The agent waiting on the user, docked above the chat bar: a card with
  // the question's options, or — for anything the chat can't read — a
  // pointer to the terminal, where it shows.
  import Icon from "../../core/ui/Icon.svelte";
  import { answer, askKind, dismiss, pickMenu, pressEsc, prompts } from "./store.svelte";

  let { sessionId, agentName, onterminal }: { sessionId: string; agentName: string; onterminal: () => void } = $props();

  const kind = $derived(askKind(sessionId));
  const p = $derived(prompts[sessionId]);
  const q = $derived(p?.structured[0]);
</script>

{#if kind === "question" && q}
  <div class="card">
    <div class="head">
      <span class="title">{q.title}</span>
      <span class="faint">{agentName} {q.kind === "permission" ? "asks for permission" : "is asking"}</span>
    </div>
    {#if q.body}<pre class="body mono">{q.body}</pre>{/if}
    <div class="options" class:row={q.kind === "permission"}>
      {#each q.options as o, i (o.id)}
        <button class="opt" disabled={!!p?.answering} onclick={() => void answer(sessionId, q, o.id)}>
          {#if q.kind !== "permission"}<span class="num">{i + 1}</span>{/if}
          <span class="label">{o.label}</span>
          {#if o.hint && q.kind !== "permission"}<span class="faint hint">{o.hint}</span>{/if}
        </button>
      {/each}
    </div>
    {#if q.allowText}<div class="faint small">Or type your own answer below.</div>{/if}
    {#if p?.error}<div class="err">{p.error}</div>{/if}
  </div>
{:else if kind === "menu" && p?.menu}
  {@const menu = p.menu}
  <div class="card">
    <div class="head">
      <span class="title">{menu.title || `${agentName} is waiting for a choice`}</span>
      <button class="ghost x" title="Dismiss" onclick={() => dismiss(sessionId)}><Icon name="x" size={13} /></button>
    </div>
    <div class="options">
      {#each menu.options as o, i (i)}
        <button class="opt" class:current={i === menu.cursor} disabled={p.busy} onclick={() => void pickMenu(sessionId, i)}>
          <span class="label">{o}</span>
        </button>
      {/each}
    </div>
    <div class="foot">
      <span class="faint small">Read from {agentName}'s screen.</span>
      <span class="acts">
        <button class="ghost link" title="Press Esc in the terminal: cancels this menu" disabled={p.busy} onclick={() => void pressEsc(sessionId)}>Esc</button>
        <button class="ghost link" onclick={onterminal}><Icon name="terminal" size={12} /> Answer in the terminal</button>
      </span>
    </div>
    {#if p.error}<div class="err">{p.error}</div>{/if}
  </div>
{:else if kind === "waiting"}
  <div class="card">
    <div class="head">
      <span class="title">{agentName} is waiting for you</span>
      <button class="ghost x" title="Dismiss" onclick={() => dismiss(sessionId)}><Icon name="x" size={13} /></button>
    </div>
    <div class="faint">Its terminal shows a prompt or a panel (such as /usage) that the chat can't read.</div>
    <div class="acts">
      <button onclick={onterminal}><Icon name="terminal" size={13} /> Answer in the terminal</button>
      <button title="Press Esc in the terminal: closes a panel or cancels a menu" onclick={() => void pressEsc(sessionId)}>Close with Esc</button>
    </div>
    {#if p?.error}<div class="err">{p.error}</div>{/if}
  </div>
{/if}

<style>
  .card { border: 1px solid var(--border-strong); background: var(--bg-2); border-radius: 10px; padding: 12px; display: flex; flex-direction: column; gap: 8px; }
  .head { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
  .title { font-weight: 600; }
  /* flex: inline, the icon sat on the text baseline, off its middle. */
  .x { display: flex; align-items: center; justify-content: center; padding: 3px; }
  .body { margin: 0; background: var(--term-bg); border-radius: var(--radius); padding: 6px 8px; font-size: 12px; white-space: pre-wrap; max-height: 160px; overflow: auto; color: var(--text-2); }
  .options { display: flex; flex-direction: column; gap: 4px; }
  .options.row { flex-direction: row; flex-wrap: wrap; }
  .opt { display: flex; gap: 8px; align-items: baseline; text-align: left; background: var(--bg-1); padding: 6px 10px; }
  .num { color: var(--text-3); }
  .label { font-weight: 500; }
  .hint { margin-left: auto; font-size: 12px; }
  .small { font-size: 12px; }
  .opt.current { border-color: var(--accent); }
  .acts { display: flex; gap: 6px; align-items: center; }
  .foot { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
  .link { font-size: 12px; color: var(--text-2); padding: 2px 4px; }
  .err { color: var(--danger); font-size: 12px; }
  button { display: inline-flex; align-items: center; gap: 6px; }
</style>
