<script lang="ts">
  // The sidebar: an icon rail (the sidebar toggle on top, a divider, the
  // views; theme and settings at the bottom) and, unless collapsed, the
  // chosen view's panel beside it. Collapsed, only the rail stays.
  import { modLabel } from "../../core/platform";
  import Icon from "../../core/ui/Icon.svelte";
  import RecentList from "../history/RecentList.svelte";
  import { config } from "../profiles/store.svelte";
  import ProjectList from "../projects/ProjectList.svelte";
  import ThemePicker from "../themes/ThemePicker.svelte";
  import UsageMenu from "../usage/UsageMenu.svelte";
  import SettingsMenu from "./SettingsMenu.svelte";
  import { layout, toggleSidebar } from "./store.svelte";

  // Sessions: every conversation in one list; Projects: a tree per project.
  type View = "sessions" | "projects";
  let view = $state<View>(localStorage.getItem("moa.sidebarTab") === "projects" ? "projects" : "sessions");

  const views: { id: View; label: string; icon: string }[] = [
    { id: "sessions", label: "Sessions", icon: "message" },
    { id: "projects", label: "Projects", icon: "folder" },
  ];

  // A view icon on the collapsed rail opens the sidebar on that view.
  function show(v: View) {
    view = v;
    localStorage.setItem("moa.sidebarTab", v);
    if (layout.sidebarCollapsed) toggleSidebar();
  }
</script>

<aside class="sidebar moa-panel" class:collapsed={layout.sidebarCollapsed}>
  <nav class="rail" aria-label="Sidebar views">
    <button class="ghost ic" title={`${layout.sidebarCollapsed ? "Show" : "Hide"} sidebar (${modLabel}Shift+B)`} aria-label={layout.sidebarCollapsed ? "Show sidebar" : "Hide sidebar"} onclick={toggleSidebar}>
      <Icon name="sidebar" size={16} />
    </button>
    <span class="divider" role="separator"></span>
    {#each views as v (v.id)}
      <button class="ghost ic" class:on={!layout.sidebarCollapsed && view === v.id} title={v.label} aria-label={v.label} aria-pressed={!layout.sidebarCollapsed && view === v.id} onclick={() => show(v.id)}>
        <Icon name={v.icon} size={16} />
      </button>
    {/each}
    <span class="fill"></span>
    {#if layout.sidebarCollapsed}<UsageMenu compact />{/if}
    <ThemePicker compact />
    <SettingsMenu />
  </nav>

  {#if !layout.sidebarCollapsed}
    <div class="panel">
      {#if view === "sessions"}
        <div class="head"><span class="title">Sessions</span></div>
        <div class="body"><RecentList /></div>
      {:else}
        <div class="body"><ProjectList /></div>
      {/if}
      {#if config.snap?.errors.length}
        <div class="errors">
          {#each config.snap.errors as e (e)}<div>{e}</div>{/each}
        </div>
      {/if}
      <div class="foot"><UsageMenu /></div>
    </div>
  {/if}
</aside>

<style>
  .sidebar { flex: none; display: flex; min-height: 0; background: var(--side-bg); border-width: var(--side-border-width); }
  .rail { width: 46px; flex: none; display: flex; flex-direction: column; align-items: center; gap: 4px; padding: 10px 0; }
  .sidebar:not(.collapsed) .rail { border-right: 1px solid var(--border); }
  .ic { width: 32px; height: 32px; padding: 0; display: flex; align-items: center; justify-content: center; border-radius: 9px; color: var(--text-2); }
  .ic:hover { color: var(--text); }
  .ic.on { background: var(--bg-3); color: var(--text); }
  .fill { flex: 1; }
  .divider { width: 22px; height: 1px; flex: none; margin: 3px 0; background: var(--border-strong); }
  .panel { width: 250px; display: flex; flex-direction: column; gap: 8px; padding: 12px 10px 10px; min-width: 0; min-height: 0; }
  .head { display: flex; align-items: center; padding: 0 2px; }
  .title { font-weight: 600; font-size: 14px; }
  .body { flex: 1; overflow: auto; min-height: 0; }
  .errors { color: var(--warning); background: var(--warning-bg); border-radius: var(--radius); padding: 6px 8px; font-size: 12px; }
  .foot { border-top: 1px solid var(--border); padding-top: 8px; }
</style>
