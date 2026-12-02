<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import RowMenu from "../../core/ui/RowMenu.svelte";
  import type { MenuItem } from "../../core/ui/menu";
  import SkeletonRows from "../../core/ui/SkeletonRows.svelte";
  import type { Profile, Project } from "../../core/types";
  import { listAllHistory, type ProfileEntry } from "../history/api";
  import HistoryDialog from "../history/HistoryDialog.svelte";
  import HistoryRow from "../history/HistoryRow.svelte";
  import DeleteProjectDialog from "./DeleteProjectDialog.svelte";
  import { config } from "../profiles/store.svelte";
  import { openSession, openTerminal, tabs } from "../tabs/store.svelte";
  import { openProjectFolder } from "../../core/wails";

  let { project, expanded, ontoggle }: { project: Project; expanded: boolean; ontoggle: () => void } = $props();

  const profiles = $derived(config.snap?.profiles ?? []);
  const openCount = $derived(tabs.sessions.filter((s) => s.projectId === project.id && s.state === "running").length);
  let recent = $state<ProfileEntry[]>([]);
  let loading = $state(false);
  let showAll = $state(false);
  let deleting = $state(false);
  let reloads = $state(0); // bumped after a rename/delete
  let menu = $state<RowMenu>();

  // The row's actions, behind ⋯ and on right click: open the folder, New ▸
  // (a session per profile, a terminal in the folder), delete the project.
  const actions = $derived.by(() => {
    const out: MenuItem[] = [];
    if (!project.missing) {
      out.push({ label: "Open in Explorer", icon: "folder", onselect: () => void openProjectFolder(project.id).catch(() => {}) });
      const fresh: MenuItem[] = profiles.map((p) => ({ label: `${p.name} session`, logo: p.provider, disabled: tabs.busyCreate, onselect: () => start(p) }));
      // "No project" is moa's own scratch folder: no use for a terminal.
      if (!project.scratch) fresh.push({ label: "Terminal", logo: "shell", disabled: tabs.busyCreate, onselect: () => void openTerminal(project.id) });
      out.push({ label: "New", icon: "plus", children: fresh });
    }
    if (!project.scratch) {
      if (out.length) out.push({ label: "", separator: true });
      out.push({ label: "Delete project…", icon: "trash", danger: true, onselect: () => (deleting = true) });
    }
    return out;
  });

  function oncontextmenu(e: MouseEvent) {
    if (!actions.length) return;
    e.preventDefault();
    void menu?.openAt(e.clientX, e.clientY);
  }

  // Every provider's conversations together: the provider is picked per
  // conversation (resume) or per new session, not up front.
  $effect(() => {
    void reloads;
    const ps = profiles;
    if (!expanded || project.missing) {
      recent = [];
      return;
    }
    loading = true;
    let live = true;
    listAllHistory(project.id, ps, 10, "", true)
      .then((r) => live && (recent = r))
      .finally(() => live && (loading = false));
    return () => (live = false);
  });

  // A tab opening, closing or getting a (new) conversation name changes
  // what the history shows. Tabs update every few seconds, so compare a
  // signature of this project's tabs and reload once things settle.
  const tabsSig = $derived(
    tabs.sessions
      .filter((s) => s.projectId === project.id)
      .map((s) => `${s.id}:${s.agentSessionId}:${s.name ?? ""}`)
      .join("|"),
  );
  let seenSig: string | undefined;
  $effect(() => {
    const sig = tabsSig;
    if (seenSig === undefined || sig === seenSig || !expanded) {
      seenSig = sig;
      return;
    }
    seenSig = sig;
    const t = setTimeout(() => reloads++, 1500);
    return () => clearTimeout(t);
  });

  function start(p: Profile) {
    void openSession(project.id, p.id, "new");
  }

  function resume(id: string, p: Profile) {
    showAll = false;
    void openSession(project.id, p.id, "resume", id);
  }

</script>

<div class="item">
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="row" class:open={expanded} {oncontextmenu}>
    <button class="name ghost" onclick={ontoggle} title={project.dir} aria-expanded={expanded}>
      <Icon name={expanded ? "chevron-down" : "chevron-right"} size={12} />
      <Icon name="folder" size={14} />
      <span class="label" class:missing={project.missing} class:scratch={project.scratch}>{project.name}</span>
    </button>
    {#if project.missing}
      <span class="warn" title={`Folder not found: ${project.dir}`}><Icon name="alert" size={13} /></span>
    {:else}
      {#if openCount}<span class="count">{openCount} open</span>{/if}
    {/if}
    <span class="acts"><RowMenu bind:this={menu} items={actions} label={`${project.name}: actions`} /></span>
  </div>
  {#if expanded}
    <div class="body">
      {#if project.missing}
        <div class="faint small">Folder not found: {project.dir}</div>
      {:else if loading && !recent.length}
        <SkeletonRows rows={3} label={`Loading ${project.name}'s history`} />
      {:else}
        {#each recent as h (h.profile.id + h.entry.id)}
          <HistoryRow entry={h.entry} {project} profile={h.profile} onpick={(id) => resume(id, h.profile)} onchanged={() => reloads++} compact />
        {:else}
          <div class="faint small">No conversations yet.</div>
        {/each}
        {#if recent.length}<button class="link ghost" onclick={() => (showAll = true)}>Show all</button>{/if}
      {/if}
    </div>
  {/if}
</div>

{#if showAll}
  <HistoryDialog {project} {profiles} onpick={resume} onchanged={() => reloads++} onclose={() => (showAll = false)} />
{/if}

{#if deleting}
  <DeleteProjectDialog {project} onclose={() => (deleting = false)} />
{/if}

<style>
  /* ⋯ shows on hover, and stays while its menu is open. */
  .acts { display: none; flex: none; }
  .row:hover .acts, .acts:has(:global(.more.open)) { display: flex; }
  .row { display: flex; align-items: center; gap: 2px; border-radius: var(--radius); padding-right: 4px; min-height: 32px; }
  .row:hover, .row.open { background: var(--bg-2); }
  .name { flex: 1; min-width: 0; display: flex; align-items: center; gap: 6px; padding: 8px 6px; border: 0; text-align: left; color: var(--text-2); }
  /* The row is highlighted as a whole; the name button adds no block of its own. */
  .name:hover { background: transparent; }
  .open .name { color: var(--text); }
  .label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--text); }
  .open .label { font-weight: 600; }
  .missing { color: var(--text-3); }
  .scratch { font-style: italic; color: var(--text-2); }
  .warn { color: var(--warning); display: flex; padding: 0 4px; }
  .count { flex: none; font-size: 11px; color: var(--text-3); padding: 0 2px; }
  /* + shows on hover, on the open project, and while its menu is open */
  .body { margin: 2px 0 6px 10px; padding-left: 8px; border-left: 1px solid var(--border-strong); display: flex; flex-direction: column; gap: 1px; }
  .small { font-size: 12px; padding: 4px; }
  .link { align-self: flex-start; color: var(--text-2); padding: 3px 4px; font-size: 12px; }
  .link:hover { color: var(--text); }
</style>
