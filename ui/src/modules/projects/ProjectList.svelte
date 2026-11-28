<script lang="ts">
  // The Projects view: a tree, one project open at a time.
  import Icon from "../../core/ui/Icon.svelte";
  import { addProject } from "../../core/wails";
  import { config, loadConfig } from "../profiles/store.svelte";
  import ProjectItem from "./ProjectItem.svelte";

  let expandedId = $state(localStorage.getItem("moa.expandedProject") ?? "");
  let error = $state("");

  // The built-in "No project" entry always comes first, apart from real projects.
  const scratch = $derived(config.snap?.projects.find((p) => p.scratch));
  const projects = $derived(config.snap?.projects.filter((p) => !p.scratch) ?? []);

  function setExpanded(id: string) {
    expandedId = id;
    localStorage.setItem("moa.expandedProject", id);
  }

  function toggle(id: string) {
    setExpanded(expandedId === id ? "" : id);
  }

  async function add() {
    error = "";
    try {
      const id = await addProject();
      if (!id) return;
      await loadConfig();
      setExpanded(id);
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }
</script>

<div class="head">
  <span class="title">Projects</span>
  <button class="ghost ic" title="Add a project folder" aria-label="Add a project folder" onclick={() => void add()}><Icon name="folder-plus" size={15} /></button>
  <button class="ghost ic" title="Collapse all" aria-label="Collapse all" onclick={() => setExpanded("")} disabled={!expandedId}><Icon name="collapse" size={15} /></button>
</div>
{#if error}<div class="err">{error}</div>{/if}
<div class="list">
  {#if scratch}
    <ProjectItem project={scratch} expanded={expandedId === scratch.id} ontoggle={() => toggle(scratch.id)} onopen={() => setExpanded(scratch.id)} />
  {/if}
  {#each projects as p (p.id)}
    <ProjectItem project={p} expanded={expandedId === p.id} ontoggle={() => toggle(p.id)} onopen={() => setExpanded(p.id)} />
  {:else}
    <div class="faint empty">No projects yet. Use <Icon name="folder-plus" size={12} /> to add a folder.</div>
  {/each}
</div>

<style>
  .head { display: flex; align-items: center; gap: 2px; padding: 0 0 6px 2px; }
  .title { flex: 1; font-weight: 600; font-size: 14px; }
  .ic { display: flex; padding: 4px; border: 0; color: var(--text-2); }
  .ic:hover:not(:disabled) { color: var(--text); }
  .list { display: flex; flex-direction: column; gap: 1px; }
  .empty { font-size: 12px; padding: 4px; line-height: 1.5; }
  .err { color: var(--danger); font-size: 12px; margin-bottom: 4px; }
</style>
