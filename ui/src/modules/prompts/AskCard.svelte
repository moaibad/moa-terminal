<script lang="ts">
  // The agent waiting on the user, docked above the chat bar: a card with
  // the question's options, or — for anything the chat can't read — a
  // pointer to the terminal, where it shows.
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import FormCard from "./FormCard.svelte";
  import OptionRow from "./OptionRow.svelte";
  import Steps from "./Steps.svelte";
  import WriteIn from "./WriteIn.svelte";
  import { isForm } from "./form.svelte";
  import { writeInKind, type Menu } from "./menu";
  import { answer, askKind, backMenu, confirmMenu, dismiss, pickMenu, pressEsc, prompts, writeInMenu } from "./store.svelte";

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
    if (canWriteIn) typing = !typing;
  }

  function sendWriteIn() {
    if (said.trim()) void writeInMenu(sessionId, said, ticked);
  }

  // What a checkbox menu's Send does: the ticks alone, or the ticks and
  // the typed row. Opening the box used to take the Send away with it,
  // which held the ticks hostage until something was typed.
  const toSend = $derived(ticked.length + (typing && said.trim() ? 1 : 0));

  function sendMenu() {
    if (typing && said.trim()) sendWriteIn();
    else if (ticked.length) void confirmMenu(sessionId, ticked);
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

  // A step already answered can be reopened with the agent's own back key;
  // the one on screen is moved past by answering it, not by a chip.
  function stepsOf(menu: Menu) {
    const st = menu.steps!;
    return { ...st, labels: st.labels.length ? st.labels : st.done.map((_, i) => `Question ${i + 1}`) };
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
        <OptionRow
          label={o.label}
          hint={q.kind === "permission" ? "" : (o.hint ?? "")}
          mark={q.kind === "permission" ? "none" : "number"}
          compact={q.kind === "permission"}
          index={i}
          {on}
          busy={on}
          disabled={!!p?.answering}
          onclick={() => pick(o.id)}
        />
      {/each}
    </div>
    {#if q.allowText}
      <WriteIn bind:value={said} send disabled={!!p?.answering} busy={sending && !picked} onsend={sendTyped} />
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
      {@const st = stepsOf(menu)}
      <Steps
        labels={st.labels}
        at={st.at}
        done={st.done}
        busy={p.busy}
        canGo={(i) => st.back && i < st.at - 1}
        ongo={(i) => void backMenu(sessionId, i)}
      />
    {/if}
    <div class="options" role={menu.multiple ? "group" : "radiogroup"}>
      {#each menu.options as o, i (i)}
        {@const box = menu.multiple && i !== menu.writeIn}
        <OptionRow
          label={o}
          hint={i === menu.writeIn && !canWriteIn ? "answer in the terminal" : ""}
          mark={i === menu.writeIn ? "pencil" : box ? "check" : "number"}
          index={i}
          on={box && ticked.includes(i)}
          current={i === menu.cursor && !menu.multiple}
          role={box ? "checkbox" : undefined}
          disabled={p.busy}
          onclick={() => onRow(menu, i)}
        />
      {/each}
    </div>
    {#if typing}
      <WriteIn
        bind:value={said}
        send={!menu.multiple}
        focus
        placeholder="Type your answer, then Enter"
        disabled={p.busy}
        busy={p.busy}
        onsend={sendWriteIn}
      />
    {/if}
    <div class="foot">
      <span class="faint small">
        {#if menu.multiple}Tick any that apply, then Send.{:else}Pick one.{/if} Read from {agentName}'s screen.
      </span>
      <span class="acts">
        {#if menu.multiple}
          <button class="primary" disabled={p.busy || !toSend} title={toSend ? "" : "Tick at least one, or type an answer"} onclick={sendMenu}>
            {#if p.busy}<Spinner size={12} />{/if} Send {toSend || ""}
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
  .small { font-size: 12px; }
  .faint.small, .pad, .foot, .err { padding: 0 6px; }
  .acts { display: flex; gap: 6px; align-items: center; }
  .foot { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
  .link { font-size: 12px; color: var(--text-2); padding: 2px 4px; }
  .err { color: var(--danger); font-size: 12px; }
  button { display: inline-flex; align-items: center; gap: 6px; }
</style>
