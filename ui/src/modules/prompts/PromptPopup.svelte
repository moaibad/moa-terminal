<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import { answer, dismiss, popupKind, prompts, refreshScreen, sendKeys, sendText } from "./store.svelte";

  let { sessionId, providerName, onterminal }: { sessionId: string; providerName: string; onterminal: () => void } = $props();

  const p = $derived(prompts[sessionId]);
  const kind = $derived(popupKind(sessionId));
  const structured = $derived(p?.structured[0]);
  let text = $state("");

  // Keep the screen snippet fresh while the generic popup is open.
  $effect(() => {
    if (kind !== "generic") return;
    const t = setInterval(() => refreshScreen(sessionId), 700);
    return () => clearInterval(t);
  });

  const keys = ["up", "down", "enter", "esc", "1", "2", "3", "4"];
  const keyLabel: Record<string, string> = { up: "↑", down: "↓", enter: "Enter", esc: "Esc" };

  function submitText() {
    const t = text.trim();
    if (!t) return;
    if (structured) void answer(sessionId, structured, "", t);
    else void sendText(sessionId, t);
    text = "";
  }
</script>

{#if kind === "structured" && structured}
  <div class="pop">
    <div class="head">
      <span class="title">{structured.title}</span>
      <span class="faint">{providerName} {structured.kind === "permission" ? "minta izin" : "bertanya"}</span>
    </div>
    {#if structured.body}<pre class="body mono">{structured.body}</pre>{/if}
    <div class="options" class:row={structured.kind === "permission"}>
      {#each structured.options as o, i (o.id)}
        <button class="opt" onclick={() => void answer(sessionId, structured, o.id)} title={o.hint ?? ""}>
          {#if structured.kind !== "permission"}<span class="faint">{i + 1}</span>{/if}
          <span>{o.label}</span>
          {#if o.hint && structured.kind !== "permission"}<span class="faint hint">{o.hint}</span>{/if}
        </button>
      {/each}
    </div>
    {#if structured.allowText}
      <form class="free" onsubmit={(e) => { e.preventDefault(); submitText(); }}>
        <input placeholder="Jawaban lain" bind:value={text} />
        <button type="submit" disabled={!text.trim()}>Kirim</button>
      </form>
    {/if}
    {#if p?.error}<div class="err">{p.error}</div>{/if}
  </div>
{:else if kind === "generic"}
  <div class="pop">
    <div class="head">
      <span class="title">{p?.manual && !p?.detected && !p?.needsInput ? "Kirim tombol ke terminal" : `${providerName} menunggu input`}</span>
      <button class="ghost x" title="Tutup" onclick={() => dismiss(sessionId)}><Icon name="x" size={13} /></button>
    </div>
    {#if p?.screen.length}
      <pre class="screen mono">{p.screen.join("\n")}</pre>
    {/if}
    <div class="keys">
      {#each keys as k (k)}
        <button onclick={() => void sendKeys(sessionId, [k])}>{keyLabel[k] ?? k}</button>
      {/each}
      <button class="right" onclick={onterminal}><Icon name="terminal" size={13} /> Buka terminal</button>
    </div>
    <form class="free" onsubmit={(e) => { e.preventDefault(); submitText(); }}>
      <input placeholder="Ketik lalu Enter (dikirim apa adanya)" bind:value={text} />
      <button type="submit" disabled={!text.trim()}>Kirim</button>
    </form>
    {#if p?.error}<div class="err">{p.error}</div>{/if}
  </div>
{/if}

<style>
  .pop { border-bottom: 1px solid var(--border); background: var(--bg-2); padding: 10px; display: flex; flex-direction: column; gap: 8px; }
  .head { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
  .title { font-weight: 600; }
  .x { padding: 2px 4px; }
  .body, .screen { margin: 0; background: var(--term-bg); border-radius: var(--radius); padding: 6px 8px; font-size: 12px; white-space: pre-wrap; max-height: 220px; overflow: auto; color: var(--text-2); }
  .options { display: flex; flex-direction: column; gap: 4px; }
  .options.row { flex-direction: row; justify-content: flex-end; }
  .opt { display: flex; gap: 8px; align-items: baseline; text-align: left; background: var(--bg-1); }
  .hint { font-size: 12px; margin-left: auto; }
  .keys { display: flex; gap: 4px; flex-wrap: wrap; }
  .keys button { padding: 2px 10px; }
  .right { margin-left: auto; display: flex; gap: 5px; align-items: center; }
  .free { display: flex; gap: 6px; }
  .free input { flex: 1; }
  .err { color: var(--danger); font-size: 12px; }
</style>
