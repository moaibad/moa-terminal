<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import { addProject } from "../../core/wails";
  import { config, loadConfig } from "../profiles/store.svelte";
  import type { Snippet } from "svelte";
  import ProjectItem from "./ProjectItem.svelte";

  // tools: extra buttons for the header row, after Add (the sidebar's toggle).
  let { tools }: { tools?: Snippet } = $props();

  let expandedId = $state(localStorage.getItem("moa.expandedProject") ?? "");
  let error = $state("");

  // The built-in "No project" entry always comes first, apart from real projects.
  const scratch = $derived(config.snap?.projects.find((p) => p.scratch));
  const projects = $derived(config.snap?.projects.filter((p) => !p.scratch) ?? []);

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
  <span class="acts">
    <button class="ghost add" title="Add a project folder" onclick={() => void add()}><Icon name="plus" size={14} /> Add</button>
    {@render tools?.()}
  </span>
</div>
{#if error}<div class="err">{error}</div>{/if}
<div class="list">
  {#if scratch}
    <ProjectItem project={scratch} expanded={expandedId === scratch.id} ontoggle={() => toggle(scratch.id)} />
    <div class="sep"></div>
  {/if}
  {#each projects as p (p.id)}
    <ProjectItem project={p} expanded={expandedId === p.id} ontoggle={() => toggle(p.id)} />
  {:else}
    <div class="faint empty">No projects yet. Click <b>Add</b> to pick a folder.</div>
  {/each}
</div>

<style>
  .head { display: flex; justify-content: space-between; align-items: center; font-size: 12px; margin-bottom: 4px; }
  .acts { display: flex; align-items: center; gap: 2px; }
  .add { display: flex; align-items: center; gap: 4px; padding: 2px 6px; color: var(--text-2); font-size: 12px; }
  .list { display: flex; flex-direction: column; gap: 2px; }
  .empty { font-size: 12px; padding: 4px; line-height: 1.5; }
  .sep { border-top: 1px solid var(--border); margin: 4px 0; }
  .err { color: var(--danger); font-size: 12px; margin-bottom: 4px; }
</style>
