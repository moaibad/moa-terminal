<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import { addProject } from "../../core/wails";
  import { config, loadConfig } from "../profiles/store.svelte";
  import ProjectItem from "./ProjectItem.svelte";

  let expandedId = $state(localStorage.getItem("moa.expandedProject") ?? "");
  let error = $state("");

  function toggle(id: string) {
    expandedId = expandedId === id ? "" : id;
    localStorage.setItem("moa.expandedProject", expandedId);
  }

  async function add() {
    error = "";
    try {
      const id = await addProject();
      if (!id) return;
      await loadConfig();
      expandedId = id;
      localStorage.setItem("moa.expandedProject", id);
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }
</script>

<div class="head">
  <span class="faint">Projects</span>
  <button class="ghost add" title="Add a project folder" onclick={() => void add()}><Icon name="plus" size={14} /> Add</button>
</div>
{#if error}<div class="err">{error}</div>{/if}
<div class="list">
  {#each config.snap?.projects ?? [] as p (p.id)}
    <ProjectItem project={p} expanded={expandedId === p.id} ontoggle={() => toggle(p.id)} />
  {:else}
    <div class="faint empty">No projects yet. Click <b>Add</b> to pick a folder.</div>
  {/each}
</div>

<style>
  .head { display: flex; justify-content: space-between; align-items: center; font-size: 12px; margin-bottom: 4px; }
  .add { display: flex; align-items: center; gap: 4px; padding: 2px 6px; color: var(--text-2); font-size: 12px; }
  .list { display: flex; flex-direction: column; gap: 2px; }
  .empty { font-size: 12px; padding: 4px; line-height: 1.5; }
  .err { color: var(--danger); font-size: 12px; margin-bottom: 4px; }
</style>
