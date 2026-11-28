<script lang="ts">
  import { config } from "../profiles/store.svelte";
  import UsageMenu from "../usage/UsageMenu.svelte";
  import Icon from "../../core/ui/Icon.svelte";
  import { toggleSidebar } from "./store.svelte";

  // Collapsed sidebar: project initials; clicking one opens the sidebar on it.
  function open(id: string) {
    localStorage.setItem("moa.expandedProject", id);
    toggleSidebar();
  }
</script>

<nav class="rail moa-panel">
  <button class="ghost dot show" title="Show sidebar (Ctrl+Shift+B)" aria-label="Show sidebar" onclick={toggleSidebar}><Icon name="sidebar" size={15} /></button>
  {#each config.snap?.projects ?? [] as p (p.id)}
    <button class="ghost dot" title={p.name} onclick={() => open(p.id)}>{p.name.slice(0, 1).toUpperCase()}</button>
  {/each}
  <div class="end"><UsageMenu compact /></div>
</nav>

<style>
  .rail {
    width: 44px; flex: none; display: flex; flex-direction: column; align-items: center; gap: 6px;
    padding: 10px 0; background: var(--side-bg); border-width: var(--side-border-width); overflow: auto;
  }
  .dot { width: 28px; height: 28px; padding: 0; font-weight: 600; color: var(--text-2); }
  .dot:hover { color: var(--text); }
  .show { margin-bottom: 4px; }
  .end { margin-top: auto; }
</style>
