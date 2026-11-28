<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import { openConfigFolder } from "../../core/wails";
  import ProfilePicker from "../profiles/ProfilePicker.svelte";
  import { config, loadConfig } from "../profiles/store.svelte";
  import ProjectList from "../projects/ProjectList.svelte";
  import UsageBadge from "../usage/UsageBadge.svelte";
</script>

<aside class="sidebar">
  <ProfilePicker />
  <UsageBadge />
  <div class="section faint">Proyek</div>
  <div class="projects"><ProjectList /></div>
  {#if config.snap?.errors.length}
    <div class="errors">
      {#each config.snap.errors as e (e)}<div>{e}</div>{/each}
    </div>
  {/if}
  <div class="foot">
    <button class="ghost" onclick={() => void openConfigFolder()}><Icon name="folder" size={14} /> Buka folder config</button>
    <button class="ghost" onclick={() => void loadConfig()} disabled={config.loading}>
      <Icon name="refresh" size={14} spin={config.loading} /> Muat ulang
    </button>
  </div>
</aside>

<style>
  .sidebar {
    width: 240px; flex: none; display: flex; flex-direction: column; gap: 10px;
    padding: 10px; background: var(--bg-1); border-right: 1px solid var(--border); min-height: 0;
  }
  .section { margin-bottom: -6px; font-size: 12px; }
  .projects { flex: 1; overflow: auto; min-height: 0; }
  .errors { color: var(--warning); background: var(--warning-bg); border-radius: var(--radius); padding: 6px 8px; font-size: 12px; }
  .foot { display: flex; flex-direction: column; gap: 2px; }
  .foot button { display: flex; align-items: center; gap: 6px; text-align: left; color: var(--text-2); padding: 4px 6px; }
</style>
