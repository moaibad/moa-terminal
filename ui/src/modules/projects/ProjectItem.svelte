<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import ProviderChip from "../../core/ui/ProviderChip.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import type { Profile, Project } from "../../core/types";
  import { listAllHistory, type ProfileEntry } from "../history/api";
  import HistoryDialog from "../history/HistoryDialog.svelte";
  import HistoryRow from "../history/HistoryRow.svelte";
  import { config } from "../profiles/store.svelte";
  import { openSession, tabs } from "../tabs/store.svelte";

  let { project, expanded, ontoggle }: { project: Project; expanded: boolean; ontoggle: () => void } = $props();

  const profiles = $derived(config.snap?.profiles ?? []);
  // One logo per provider on the New button, in profile order.
  const providers = $derived([...new Set(profiles.map((p) => p.provider))]);
  const openCount = $derived(tabs.sessions.filter((s) => s.projectId === project.id && s.state === "running").length);
  let recent = $state<ProfileEntry[]>([]);
  let loading = $state(false);
  let showAll = $state(false);
  let picking = $state(false); // the New menu is open
  let reloads = $state(0); // bumped after a rename/delete
  let menuRoot = $state<HTMLDivElement>();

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

<div class="item" class:open={expanded}>
  <button class="name ghost" onclick={ontoggle} title={project.dir}>
    <Icon name={expanded ? "chevron-down" : "chevron-right"} size={14} />
    <span class="label" class:missing={project.missing} class:scratch={project.scratch}>{project.name}</span>
    {#if project.missing}<span class="warn" title="Folder not found"><Icon name="alert" size={13} /></span>{/if}
    {#if openCount}<span class="count">{openCount} open</span>{/if}
  </button>
  {#if expanded}
    <div class="body">
      {#if project.missing}
        <div class="faint small">Folder not found: {project.dir}</div>
      {:else}
        <div class="new" bind:this={menuRoot}>
          <button class="newbtn" onclick={() => (picking = !picking)} disabled={!profiles.length || tabs.busyCreate} aria-expanded={picking}>
            <Icon name="plus" size={13} /> New
            <span class="logos">{#each providers as pv (pv)}<ProviderLogo provider={pv} size={12} />{/each}</span>
            <Icon name="chevron-down" size={12} />
          </button>
          {#if picking}
            <div class="menu" role="menu">
              {#each profiles as p (p.id)}
                <button class="ghost opt" role="menuitem" onclick={() => start(p)}>
                  <ProviderChip provider={p.provider} name={p.name} />
                </button>
              {/each}
            </div>
          {/if}
        </div>
        <div class="faint small">History</div>
        {#each recent as h (h.profile.id + h.entry.id)}
          <HistoryRow entry={h.entry} {project} profile={h.profile} onpick={(id) => resume(id, h.profile)} onchanged={() => reloads++} compact />
        {:else}
          <div class="faint small">{loading ? "Loading…" : "No history yet."}</div>
        {/each}
        <button class="link ghost" onclick={() => (showAll = true)}>All history</button>
      {/if}
    </div>
  {/if}
</div>

{#if showAll}
  <HistoryDialog {project} {profiles} onpick={resume} onchanged={() => reloads++} onclose={() => (showAll = false)} />
{/if}

<style>
  .item { border: 1px solid transparent; border-radius: var(--radius); }
  .item.open { border-color: var(--border-strong); background: var(--bg-1); }
  .name { width: 100%; display: flex; align-items: center; gap: 6px; padding: 6px; text-align: left; }
  .label { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .open .label { font-weight: 600; }
  .missing { color: var(--text-3); }
  .scratch { font-style: italic; color: var(--text-2); }
  .warn { color: var(--warning); }
  .count { flex: none; font-size: 11px; color: var(--text-3); }
  .body { padding: 0 8px 8px; display: flex; flex-direction: column; gap: 2px; }
  .new { position: relative; margin: 2px 0 6px; }
  .newbtn { width: 100%; display: flex; align-items: center; justify-content: center; gap: 6px; padding: 4px; background: var(--bg-2); }
  .logos { display: inline-flex; gap: 4px; color: var(--text-2); }
  .menu {
    position: absolute; z-index: 20; top: calc(100% + 4px); left: 0; right: 0; display: flex; flex-direction: column; gap: 2px;
    padding: 4px; background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--border-strong); border-radius: var(--radius); box-shadow: var(--pop-shadow);
  }
  .opt { display: flex; padding: 5px 6px; text-align: left; }
  .opt :global(.chip) { font-size: 12px; background: transparent; padding: 0; }
  .small { font-size: 12px; }
  .link { color: var(--accent); text-align: left; padding: 3px 4px; font-size: 12px; }
</style>
