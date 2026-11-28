<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import { openConfigFolder } from "../../core/wails";
  import { config, loadConfig } from "../profiles/store.svelte";
  import ProjectList from "../projects/ProjectList.svelte";
  import ThemePicker from "../themes/ThemePicker.svelte";
  import UsageMenu from "../usage/UsageMenu.svelte";
  import { toggleSidebar } from "./store.svelte";
</script>

<aside class="sidebar moa-panel">
  <div class="brand">
    <span class="word">moa</span>
    <button class="ghost hide" title="Hide sidebar (Ctrl+Shift+B)" aria-label="Hide sidebar" onclick={toggleSidebar}><Icon name="sidebar" size={15} /></button>
  </div>
  <div class="projects"><ProjectList /></div>
  {#if config.snap?.errors.length}
    <div class="errors">
      {#each config.snap.errors as e (e)}<div>{e}</div>{/each}
    </div>
  {/if}
  <div class="foot">
    <UsageMenu />
    <ThemePicker />
    <button class="ghost" onclick={() => void openConfigFolder()}><Icon name="folder" size={14} /> Open config folder</button>
    <button class="ghost" onclick={() => void loadConfig()} disabled={config.loading}>
      <Icon name="refresh" size={14} spin={config.loading} /> Reload
    </button>
  </div>
</aside>

<style>
  .sidebar {
    width: 256px; flex: none; display: flex; flex-direction: column; gap: 10px;
    padding: 12px 10px 10px; background: var(--side-bg); border-width: var(--side-border-width); min-height: 0;
  }
  .brand { display: flex; align-items: center; justify-content: space-between; padding: 0 0 2px 6px; }
  .word { font-weight: 700; font-size: 15px; letter-spacing: -0.02em; }
  .hide { display: flex; padding: 4px 6px; color: var(--text-2); }
  .projects { flex: 1; overflow: auto; min-height: 0; }
  .errors { color: var(--warning); background: var(--warning-bg); border-radius: var(--radius); padding: 6px 8px; font-size: 12px; }
  .foot { display: flex; flex-direction: column; gap: 2px; border-top: 1px solid var(--border); padding-top: 8px; }
  .foot button { display: flex; align-items: center; gap: 6px; text-align: left; color: var(--text-2); padding: 4px 6px; }
</style>
