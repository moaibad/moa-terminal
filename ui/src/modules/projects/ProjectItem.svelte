<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import ProviderChip from "../../core/ui/ProviderChip.svelte";
  import SkeletonRows from "../../core/ui/SkeletonRows.svelte";
  import type { Profile, Project } from "../../core/types";
  import { listAllHistory, type ProfileEntry } from "../history/api";
  import HistoryDialog from "../history/HistoryDialog.svelte";
  import HistoryRow from "../history/HistoryRow.svelte";
  import DeleteProjectDialog from "./DeleteProjectDialog.svelte";
  import { config } from "../profiles/store.svelte";
  import { openSession, tabs } from "../tabs/store.svelte";

  // ontoggle opens or closes this project; onopen only opens it (the +
  // button on a closed project).
  let { project, expanded, ontoggle, onopen }: { project: Project; expanded: boolean; ontoggle: () => void; onopen: () => void } = $props();

  const profiles = $derived(config.snap?.profiles ?? []);
  const openCount = $derived(tabs.sessions.filter((s) => s.projectId === project.id && s.state === "running").length);
  let recent = $state<ProfileEntry[]>([]);
  let loading = $state(false);
  let showAll = $state(false);
  let deleting = $state(false);
  let picking = $state(false); // the New menu is open
  let reloads = $state(0); // bumped after a rename/delete
  let menuRoot = $state<HTMLDivElement>(); // this project: a click outside it closes the menu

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
    listAllHistory(project.id, ps, 10)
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

  function newSession() {
    if (!expanded) onopen();
    picking = !picking;
  }

  function start(p: Profile) {
    picking = false;
    void openSession(project.id, p.id, "new");
  }

  function resume(id: string, p: Profile) {
    showAll = false;
    void openSession(project.id, p.id, "resume", id);
  }

  function onwindowclick(e: MouseEvent) {
    if (picking && menuRoot && !menuRoot.contains(e.target as Node)) picking = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && (picking = false)} />

<div class="item" bind:this={menuRoot}>
  <div class="row" class:open={expanded}>
    <button class="name ghost" onclick={ontoggle} title={project.dir} aria-expanded={expanded}>
      <Icon name={expanded ? "chevron-down" : "chevron-right"} size={12} />
      <Icon name="folder" size={14} />
      <span class="label" class:missing={project.missing} class:scratch={project.scratch}>{project.name}</span>
    </button>
    {#if project.missing}
      <span class="warn" title={`Folder not found: ${project.dir}`}><Icon name="alert" size={13} /></span>
    {:else}
      {#if openCount}<span class="count">{openCount} open</span>{/if}
      <button class="ghost plus" class:on={picking} title={`New session in ${project.name}`} aria-label={`New session in ${project.name}`} aria-expanded={picking} aria-haspopup="menu" onclick={newSession} disabled={!profiles.length || tabs.busyCreate}>
        <Icon name="plus" size={13} />
      </button>
    {/if}
    {#if !project.scratch}
      <button class="ghost del" title={`Delete ${project.name}…`} aria-label={`Delete ${project.name}`} onclick={() => (deleting = true)}>
        <Icon name="trash" size={13} />
      </button>
    {/if}
  </div>
  {#if expanded}
    <div class="body">
      {#if picking}
        <div class="menu moa-pop" role="menu">
          {#each profiles as p (p.id)}
            <button class="ghost opt" role="menuitem" onclick={() => start(p)}>
              <ProviderChip provider={p.provider} name={p.name} />
            </button>
          {/each}
        </div>
      {/if}
      {#if project.missing}
        <div class="faint small">Folder not found: {project.dir}</div>
      {:else if loading && !recent.length}
        <SkeletonRows rows={3} label={`Loading ${project.name}'s history`} />
      {:else}
        {#each recent as h (h.profile.id + h.entry.id)}
          <HistoryRow entry={h.entry} {project} profile={h.profile} onpick={(id) => resume(id, h.profile)} onchanged={() => reloads++} compact />
        {:else}
          <div class="faint small">No conversations yet. Start one with <Icon name="plus" size={11} />.</div>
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
  .del { display: none; padding: 3px; border: 0; color: var(--text-2); }
  .row:hover .del { display: flex; }
  .del:hover { color: var(--danger); background: transparent; }
  .plus { display: none; padding: 3px; border: 0; color: var(--text-2); }
  .row:hover .plus, .row.open .plus, .plus.on { display: flex; }
  .plus:hover, .plus.on { color: var(--text); background: transparent; }
  .body { margin: 2px 0 6px 10px; padding-left: 8px; border-left: 1px solid var(--border-strong); display: flex; flex-direction: column; gap: 1px; }
  .menu { display: flex; flex-direction: column; gap: 2px; padding: 4px; margin: 2px 0 4px; border: 1px solid var(--border-strong); border-radius: 10px; }
  .opt { display: flex; padding: 6px; text-align: left; }
  .small { font-size: 12px; padding: 4px; }
  .link { align-self: flex-start; color: var(--text-2); padding: 3px 4px; font-size: 12px; }
  .link:hover { color: var(--text); }
</style>
