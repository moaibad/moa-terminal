<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import { openConfigFolder } from "../../core/wails";
  import { config, loadConfig } from "../profiles/store.svelte";
  import RecentList from "../history/RecentList.svelte";
  import ProjectList from "../projects/ProjectList.svelte";
  import ThemePicker from "../themes/ThemePicker.svelte";
  import UsageMenu from "../usage/UsageMenu.svelte";
  import { toggleSidebar } from "./store.svelte";

  // Sessions: every conversation in one list; Projects: grouped by project.
  type Tab = "sessions" | "projects";
  let tab = $state<Tab>(localStorage.getItem("moa.sidebarTab") === "projects" ? "projects" : "sessions");

  function show(t: Tab) {
    tab = t;
    localStorage.setItem("moa.sidebarTab", t);
  }
</script>

<aside class="sidebar moa-panel">
  <div class="tabsrow">
    <div class="seg" role="tablist" aria-label="Sidebar">
      <button role="tab" class:on={tab === "sessions"} aria-selected={tab === "sessions"} onclick={() => show("sessions")}>Sessions</button>
      <button role="tab" class:on={tab === "projects"} aria-selected={tab === "projects"} onclick={() => show("projects")}>Projects</button>
    </div>
    <button class="ghost hide" title="Hide sidebar (Ctrl+Shift+B)" aria-label="Hide sidebar" onclick={toggleSidebar}><Icon name="sidebar" size={15} /></button>
  </div>
  <div class="projects">
    {#if tab === "sessions"}
      <RecentList />
    {:else}
      <ProjectList />
    {/if}
  </div>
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
  .hide { display: flex; padding: 3px 5px; color: var(--text-2); }
  .tabsrow { display: flex; align-items: center; gap: 6px; }
  .seg { flex: 1; display: flex; border: 1px solid var(--border-strong); border-radius: var(--radius); overflow: hidden; }
  .seg button { flex: 1; border: 0; border-radius: 0; padding: 4px 8px; font-size: 12px; color: var(--text-2); background: transparent; }
  .seg button.on { background: var(--bg-3); color: var(--text); font-weight: 600; }
  .projects { flex: 1; overflow: auto; min-height: 0; }
  .errors { color: var(--warning); background: var(--warning-bg); border-radius: var(--radius); padding: 6px 8px; font-size: 12px; }
  .foot { display: flex; flex-direction: column; gap: 2px; border-top: 1px solid var(--border); padding-top: 8px; }
  .foot button { display: flex; align-items: center; gap: 6px; text-align: left; color: var(--text-2); padding: 4px 6px; }
</style>
