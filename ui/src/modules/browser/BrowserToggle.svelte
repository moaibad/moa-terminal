<script lang="ts">
  // The tab bar's Browser button: shows or hides the active session's pane.
  // A dot means an agent used the page while it wasn't shown.
  import Icon from "../../core/ui/Icon.svelte";
  import { modLabel } from "../../core/platform";
  import { activeSession } from "../tabs/store.svelte";
  import { paneOf, togglePane } from "./store.svelte";

  const s = $derived(activeSession());
  const p = $derived(s ? paneOf(s.id) : null);
</script>

{#if s && p}
  <button class="ghost tb" class:on={p.open} title={`Browser (${modLabel}Shift+P)`} aria-pressed={p.open} onclick={() => togglePane(s)}>
    <Icon name="globe" size={14} /> Browser
    {#if p.agentMark}<span class="dot" title="An agent used the page"></span>{/if}
  </button>
{/if}

<style>
  .tb { --wails-draggable: no-drag; display: flex; align-items: center; gap: 5px; padding: 3px 10px; margin-right: 6px; border: 1px solid var(--border-strong); border-radius: var(--radius); color: var(--text-2); font-size: 12px; position: relative; }
  .tb.on { background: var(--bg-3); color: var(--text); font-weight: 600; }
  .dot { position: absolute; top: 2px; right: 3px; width: 6px; height: 6px; border-radius: 50%; background: var(--accent); }
</style>
