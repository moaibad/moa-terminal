<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import { profileById } from "../profiles/store.svelte";
  import { activeSession, setView, viewOf } from "../tabs/store.svelte";

  const s = $derived(activeSession());
  const view = $derived(s ? viewOf(s.id) : "chat");
  const chatOk = $derived(s ? (profileById(s.profileId)?.capabilities.transcript ?? true) : false);
</script>

{#if s}
  <div class="toggle" role="group" aria-label="View">
    <button class:on={view === "chat"} disabled={!chatOk} title={chatOk ? "Chat (Ctrl+Shift+M)" : "Chat view is not supported for this agent yet"} onclick={() => setView(s.id, "chat")}>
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
