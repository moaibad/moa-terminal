<script lang="ts">
  // The agent waiting on the user, docked above the chat bar: a card with
  // the question's options, or — for anything the chat can't read — a
  // pointer to the terminal, where it shows.
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import FormCard from "./FormCard.svelte";
  import { isForm } from "./form.svelte";
  import { writeInKind, type Menu } from "./menu";
  import { answer, askKind, confirmMenu, dismiss, pickMenu, pressEsc, prompts, writeInMenu } from "./store.svelte";

  let { sessionId, agentName, onterminal }: { sessionId: string; agentName: string; onterminal: () => void } = $props();

  const kind = $derived(askKind(sessionId));
  const p = $derived(prompts[sessionId]);
  const q = $derived(p?.structured[0]);
  // The option clicked, so its row shows the answer going out: the card
  // stays until the agent takes it, which can take a moment.
  let picked = $state("");
  const sending = $derived(!!q && p?.answering === q.id);

  function pick(id: string) {
    if (!q) return;
    picked = id;
    void answer(sessionId, q, id);
  }

  // A checkbox menu is filled in here and sent whole, so what is ticked
  // lives in the card until then. A new prompt (sig) starts it empty.
  let ticked = $state<number[]>([]);
  let typing = $state(false);
  let said = $state("");
  // A new prompt, menu or question, starts the card empty.
  const sig = $derived(`${p?.sig ?? ""}|${q?.id ?? ""}`);
  $effect(() => {
    void sig;
    ticked = [];
    typing = false;
    said = "";
  });

  function tick(i: number) {
    ticked = ticked.includes(i) ? ticked.filter((x) => x !== i) : [...ticked, i];
  }

  // The write-in row needs the agent's own way in (menu.ts): claude's row
  // is typed into where it stands, agy's opens a field. For an agent moa
  // hasn't been taught, the row stays visible but the terminal answers it.
  const canWriteIn = $derived(!!writeInKind(sessionId));

  function openWriteIn() {
    if (canWriteIn) typing = true;
  }

  function sendWriteIn() {
    if (said.trim()) void writeInMenu(sessionId, said, ticked);
  }

  // A structured question that takes a typed answer gets its box here too.
  // Pointing at the chat bar left the card looking like options only, and
  // the agent's own "type your own" option read as one more of them.
  function sendTyped() {
    if (!q || !said.trim() || p?.answering) return;
    picked = "";
    void answer(sessionId, q, "", said.trim());
  }

  function onRow(menu: Menu, i: number) {
    if (i === menu.writeIn) openWriteIn();
    else if (menu.multiple) tick(i);
    else void pickMenu(sessionId, i);
  }
</script>

{#if kind === "question" && isForm(q)}
  <FormCard {sessionId} {agentName} prompt={q} />
{:else if kind === "question" && q}
  <div class="card moa-pop">
    <div class="head">
      <span class="title">{q.title}</span>
      <span class="faint">{agentName} {q.kind === "permission" ? "asks for permission" : "is asking"}</span>
    </div>
    {#if q.body}<pre class="body mono">{q.body}</pre>{/if}
    <div class="options" class:row={q.kind === "permission"}>
      {#each q.options as o, i (o.id)}
        {@const on = sending && picked === o.id}
        <button class="opt" class:picked={on} disabled={!!p?.answering} onclick={() => pick(o.id)}>
          {#if q.kind !== "permission"}<span class="num">{i + 1}</span>{/if}
          <span class="label">{o.label}</span>
          {#if on}<span class="end"><Spinner size={12} /></span>
          {:else if o.hint && q.kind !== "permission"}<span class="faint hint">{o.hint}</span>{/if}
        </button>
      {/each}
    </div>
    {#if q.allowText}
      <div class="writein">
        <Icon name="pencil" size={13} />
        <input
          class="said"
          placeholder="Or type your own answer, then Enter"
          bind:value={said}
          disabled={!!p?.answering}
          onkeydown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              sendTyped();
            }
          }}
        />
        <button class="primary" disabled={!!p?.answering || !said.trim()} onclick={sendTyped}>
          {#if sending && !picked}<Spinner size={12} />{/if} Send
        </button>
      </div>
    {/if}
    {#if p?.error}<div class="err">{p.error}</div>{/if}
  </div>
{:else if kind === "menu" && p?.menu}
  {@const menu = p.menu}
  <div class="card moa-pop">
    <div class="head">
      <span class="title">{menu.title || `${agentName} is waiting for a choice`}</span>
      <button class="ghost x" title="Dismiss" onclick={() => dismiss(sessionId)}><Icon name="x" size={13} /></button>
    </div>
    {#if menu.steps}
      {@const st = menu.steps}
      <div class="steps">
        {#each st.done as done, i (i)}
          <span class="step" class:now={i === st.at - 1} class:done>
            {#if done}<Icon name="check" size={11} />{/if}{st.labels[i] ?? i + 1}
          </span>
        {/each}
        <span class="faint small">{st.at} of {st.count}</span>
      </div>
    {/if}
    <div class="options" role={menu.multiple ? "group" : "radiogroup"}>
      {#each menu.options as o, i (i)}
        {@const box = menu.multiple && i !== menu.writeIn}
        {@const on = ticked.includes(i)}
        <button
          class="opt"
          class:current={i === menu.cursor && !menu.multiple}
          class:chosen={box && on}
          role={box ? "checkbox" : undefined}
          aria-checked={box ? on : undefined}
          disabled={p.busy}
          onclick={() => onRow(menu, i)}
        >
          {#if box}<span class="num">{#if on}<Icon name="check" size={12} />{/if}</span>{/if}
          {#if i === menu.writeIn}<Icon name="pencil" size={13} />{/if}
          <span class="label">{o}</span>
          {#if i === menu.writeIn && !canWriteIn}<span class="faint hint">answer in the terminal</span>{/if}
        </button>
      {/each}
    </div>
    {#if typing}
      <div class="writein">
        <input
          class="said"
          {@attach (el) => el.focus()}
          placeholder="Type your answer, then Enter"
          bind:value={said}
          disabled={p.busy}
          onkeydown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              sendWriteIn();
            }
          }}
        />
        <button class="primary" disabled={p.busy || !said.trim()} onclick={sendWriteIn}>
          {#if p.busy}<Spinner size={12} />{/if} Send
        </button>
      </div>
    {/if}
    <div class="foot">
      <span class="faint small">
        {#if menu.multiple}Tick any that apply, then Send.{:else if menu.steps}Step {menu.steps.at} of {menu.steps.count}, read from {agentName}'s screen.{:else}Read from {agentName}'s screen.{/if}
      </span>
      <span class="acts">
        {#if menu.multiple && !typing}
          <button class="primary" disabled={p.busy || !ticked.length} title={ticked.length ? "" : "Tick at least one"} onclick={() => void confirmMenu(sessionId, ticked)}>
            {#if p.busy}<Spinner size={12} />{/if} Send {ticked.length || ""}
          </button>
        {/if}
        <button class="ghost link" title="Press Esc in the terminal: cancels this menu" disabled={p.busy} onclick={() => void pressEsc(sessionId)}>Esc</button>
        <button class="ghost link" onclick={onterminal}><Icon name="terminal" size={12} /> Answer in the terminal</button>
      </span>
    </div>
    {#if p.error}<div class="err">{p.error}</div>{/if}
  </div>
{:else if kind === "waiting"}
  <div class="card moa-pop">
    <div class="head">
      <span class="title">{agentName} is waiting for you</span>
      <button class="ghost x" title="Dismiss" onclick={() => dismiss(sessionId)}><Icon name="x" size={13} /></button>
    </div>
    <div class="faint pad">Its terminal shows a prompt or a panel (such as /usage) that the chat can't read.</div>
    <div class="acts pad">
      <button onclick={onterminal}><Icon name="terminal" size={13} /> Answer in the terminal</button>
      <button title="Press Esc in the terminal: closes a panel or cancels a menu" onclick={() => void pressEsc(sessionId)}>Close with Esc</button>
    </div>
    {#if p?.error}<div class="err">{p.error}</div>{/if}
  </div>
{/if}

<style>
  /* The card floats over the chat like a menu does, so it is made of the
     same surface (--pop-*) and its options are a menu's rows. */
  .card { border: 1px solid var(--pop-border); border-radius: var(--pop-radius); padding: 10px var(--menu-pad) var(--menu-pad); display: flex; flex-direction: column; gap: 6px; }
  .head { display: flex; justify-content: space-between; align-items: center; gap: 8px; padding: 0 6px; }
  .title { font-weight: 600; }
  /* flex: inline, the icon sat on the text baseline, off its middle. */
  .x { display: flex; align-items: center; justify-content: center; padding: 3px; }
  .body { margin: 0 6px; background: var(--term-bg); border-radius: var(--radius); padding: 6px 8px; font-size: 12px; white-space: pre-wrap; max-height: 160px; overflow: auto; color: var(--text-2); }
  .options { display: flex; flex-direction: column; gap: 2px; }
  .options.row { flex-direction: row; flex-wrap: wrap; gap: 6px; padding: 0 6px; }
  /* Scoped, these beat the global button:hover; so hover and press are
     spelled out here or a row gives no feedback at all. */
  .opt { display: flex; gap: 10px; align-items: center; text-align: left; background: transparent; border: 1px solid transparent; border-radius: var(--menu-item-radius); padding: 7px 8px; color: var(--text); transition: background 0.12s, border-color 0.12s, transform 0.06s; }
  .opt:hover:not(:disabled), .opt:focus-visible { background: var(--bg-3); outline: none; }
  .opt:active:not(:disabled) { background: var(--accent-bg); transform: scale(0.992); }
  .opt:focus-visible { border-color: var(--border-strong); }
  .opt:disabled { opacity: 0.5; cursor: default; }
  .opt.picked, .opt.picked:disabled { opacity: 1; background: var(--accent-bg); border-color: var(--border-strong); }
  .options.row .opt { border-color: var(--border-strong); padding: 5px 12px; }
  .num { flex: none; display: inline-grid; place-items: center; width: 20px; height: 20px; border: 1px solid var(--border-strong); border-radius: 6px; font-size: 11px; color: var(--text-3); font-variant-numeric: tabular-nums; transition: color 0.12s, border-color 0.12s; }
  .opt:hover:not(:disabled) .num, .opt.picked .num { color: var(--text); border-color: var(--text-3); }
  .label { font-weight: 500; }
  .hint, .end { margin-left: auto; font-size: 12px; text-align: right; }
  .end { display: inline-flex; }
  .small { font-size: 12px; }
  .faint.small, .pad, .foot, .err { padding: 0 6px; }
  .opt.current { border-color: var(--border-strong); background: var(--bg-2); }
  .opt.chosen { background: var(--accent-bg); border-color: var(--border-strong); }
  .opt.chosen .num { background: var(--primary-bg); border-color: var(--primary-border); color: var(--primary-fg); }
  .steps { display: flex; gap: 6px; align-items: center; flex-wrap: wrap; padding: 0 6px 2px; }
  .step { display: inline-flex; align-items: center; gap: 4px; font-size: 12px; padding: 2px 8px; border-radius: 999px; border: 1px solid var(--border-strong); color: var(--text-3); }
  .step.done { color: var(--text-2); }
  .step.now { color: var(--text); border-color: var(--text-3); background: var(--bg-3); }
  .writein { display: flex; gap: 6px; align-items: center; padding: 2px 6px 0; }
  .said { flex: 1; min-width: 0; padding: 6px 9px; font-size: 13px; color: var(--text); background: var(--term-bg); border: 1px solid var(--border-strong); border-radius: var(--menu-item-radius); }
  .said:focus { outline: none; border-color: var(--accent); }
  .acts { display: flex; gap: 6px; align-items: center; }
  .foot { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
  .link { font-size: 12px; color: var(--text-2); padding: 2px 4px; }
  .err { color: var(--danger); font-size: 12px; }
  button { display: inline-flex; align-items: center; gap: 6px; }
</style>
