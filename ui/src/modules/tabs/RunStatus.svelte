<script lang="ts">
  // Title bar chips: how many sessions run, and how many wait on you. A
  // click on "needs you" shows the first tab that waits.
  import { askKind } from "../prompts/store.svelte";
  import { activate, tabs } from "./store.svelte";

  const running = $derived(tabs.sessions.filter((s) => s.state === "running").length);
  const waiting = $derived(tabs.sessions.filter((s) => s.state === "running" && askKind(s.id)));
</script>

{#if running}
  <span class="chip" title="Sessions running"><span class="dot"></span>{running} running</span>
{/if}
{#if waiting.length}
  <button class="chip needs" title="Show the tab that waits for you" onclick={() => activate(waiting[0].id)}>
    {waiting.length} needs you
  </button>
{/if}

<style>
  .chip { flex: none; display: flex; align-items: center; gap: 6px; padding: 3px 10px; border-radius: 999px; border: 1px solid var(--border); font-size: 12px; color: var(--text-2); white-space: nowrap; }
  .dot { width: 6px; height: 6px; border-radius: 50%; background: var(--accent); }
  .needs { border-color: transparent; background: var(--bg-3); color: var(--text); font-weight: 600; }
  .needs:hover { background: var(--bg-3); filter: brightness(1.15); }
</style>
