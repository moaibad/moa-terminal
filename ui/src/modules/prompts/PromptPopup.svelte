<script lang="ts">
  // A slim strip above the chat bar. It never has its own text field: the
  // chat bar is the only place to type. Structured prompts show their
  // options; otherwise it offers keys for TUI menus (the menu itself is
  // visible in the terminal).
  import Icon from "../../core/ui/Icon.svelte";
  import { answer, dismiss, popupKind, prompts, sendKeys } from "./store.svelte";

  let { sessionId, agentName, inChat, onterminal }: {
    sessionId: string;
    agentName: string;
    inChat: boolean;
    onterminal: () => void;
  } = $props();

  const p = $derived(prompts[sessionId]);
  const kind = $derived(popupKind(sessionId));
  const structured = $derived(p?.structured[0]);

  const keys = ["up", "down", "enter", "esc", "1", "2", "3", "4"];
  const keyLabel: Record<string, string> = { up: "↑", down: "↓", enter: "Enter", esc: "Esc" };
</script>

{#if kind === "structured" && structured}
  <div class="strip">
    <div class="head">
      <span class="title">{structured.title}</span>
      <span class="faint">{agentName} {structured.kind === "permission" ? "asks for permission" : "is asking"}</span>
    </div>
    {#if structured.body}<pre class="body mono">{structured.body}</pre>{/if}
    <div class="options">
      {#each structured.options as o, i (o.id)}
        <button onclick={() => void answer(sessionId, structured, o.id)} title={o.hint ?? ""}>
          {#if structured.kind !== "permission"}<span class="faint">{i + 1}</span>{/if}
          {o.label}
        </button>
      {/each}
    </div>
    {#if p?.error}<div class="err">{p.error}</div>{/if}
  </div>
{:else if kind === "keys"}
  <div class="strip row">
    <span class="faint label">{p?.manual && !p?.detected && !p?.needsInput ? "Send keys" : `${agentName} is waiting for a choice`}</span>
    {#each keys as k (k)}
      <button class="key" onclick={() => void sendKeys(sessionId, [k])}>{keyLabel[k] ?? k}</button>
    {/each}
    <span class="spacer"></span>
    {#if inChat}
      <button class="ghost" onclick={onterminal}><Icon name="terminal" size={13} /> Show terminal</button>
    {/if}
    <button class="ghost x" title="Close" onclick={() => dismiss(sessionId)}><Icon name="x" size={13} /></button>
    {#if p?.error}<div class="err">{p.error}</div>{/if}
  </div>
{/if}

<style>
  .strip { margin: 0 auto; width: calc(100% - 28px); max-width: 860px; display: flex; flex-direction: column; gap: 6px; padding: 8px 0 0; }
  .strip.row { flex-direction: row; flex-wrap: wrap; align-items: center; gap: 4px; }
  .head { display: flex; justify-content: space-between; gap: 8px; }
  .title { font-weight: 600; }
  .label { margin-right: 6px; font-size: 12px; }
  .body { margin: 0; background: var(--term-bg); border-radius: var(--radius); padding: 6px 8px; font-size: 12px; white-space: pre-wrap; max-height: 120px; overflow: auto; color: var(--text-2); }
  .options { display: flex; flex-wrap: wrap; gap: 6px; }
  .options button { display: flex; gap: 6px; align-items: baseline; background: var(--bg-1); }
  .key { padding: 2px 9px; }
  .spacer { flex: 1; }
  .x { padding: 2px 4px; }
  .err { color: var(--danger); font-size: 12px; width: 100%; }
</style>
