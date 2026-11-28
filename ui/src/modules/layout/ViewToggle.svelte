<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import { activeSession, chatSupported, effectiveView, setView } from "../tabs/store.svelte";

  const s = $derived(activeSession());
  // Agents without a chat view only have their terminal: no toggle at all.
  const chatOk = $derived(s ? chatSupported(s) : false);
  // What the tab shows, not what was stored for it.
  const view = $derived(s ? effectiveView(s) : "chat");
</script>

{#if s && chatOk}
  <div class="toggle" role="group" aria-label="View">
    <button class:on={view === "chat"} title="Chat (Ctrl+Shift+M)" onclick={() => setView(s.id, "chat")}>
      <Icon name="message" size={14} /> Chat
    </button>
    <button class:on={view === "terminal"} title="Terminal (Ctrl+Shift+M)" onclick={() => setView(s.id, "terminal")}>
      <Icon name="terminal" size={14} /> Terminal
    </button>
  </div>
{/if}

<style>
  .toggle { display: flex; border: 1px solid var(--border-strong); border-radius: var(--radius); overflow: hidden; margin: 0 8px; }
  button { border: 0; border-radius: 0; padding: 3px 10px; display: flex; gap: 5px; align-items: center; color: var(--text-2); }
  button.on { background: var(--bg-3); color: var(--text); font-weight: 600; }
</style>
