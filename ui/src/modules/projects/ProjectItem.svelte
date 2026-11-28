<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import type { HistoryEntry, Project } from "../../core/types";
  import { listHistory, relTime } from "../history/api";
  import HistoryDialog from "../history/HistoryDialog.svelte";
  import { config, selectedProfile } from "../profiles/store.svelte";
  import { openSession, tabs } from "../tabs/store.svelte";

  let { project, expanded, ontoggle }: { project: Project; expanded: boolean; ontoggle: () => void } = $props();

  const profile = $derived(selectedProfile());
  let recent = $state<HistoryEntry[]>([]);
  let loading = $state(false);
  let showAll = $state(false);

  // Reload the short list whenever this project opens or the profile changes.
  $effect(() => {
    if (!expanded || !profile?.capabilities.history || project.missing) {
      recent = [];
      return;
    }
    const pid = profile.id;
    loading = true;
    listHistory(project.id, pid, 10)
      .then((r) => (recent = r))
      .catch(() => (recent = []))
      .finally(() => (loading = false));
  });

  function start(mode: "new" | "continue") {
    if (profile) void openSession(project.id, profile.id, mode);
  }

  function resume(id: string) {
    showAll = false;
    if (profile) void openSession(project.id, profile.id, "resume", id);
  }
</script>

<div class="item" class:open={expanded}>
  <button class="name ghost" onclick={ontoggle} title={project.dir}>
    <Icon name={expanded ? "chevron-down" : "chevron-right"} size={14} />
    <span class="label" class:missing={project.missing} class:scratch={project.scratch}>{project.name}</span>
    {#if project.missing}<span class="warn" title="Folder not found"><Icon name="alert" size={13} /></span>{/if}
  </button>
  {#if expanded}
    <div class="body">
      {#if project.missing}
        <div class="faint small">Folder not found: {project.dir}</div>
      {:else}
        <div class="actions">
          <button onclick={() => start("new")} disabled={!profile || tabs.busyCreate}>New</button>
          <button onclick={() => start("continue")} disabled={!profile || tabs.busyCreate}>Continue</button>
        </div>
        {#if profile?.capabilities.history}
          <div class="faint small">History</div>
          {#each recent as h (h.id)}
            <button class="hist ghost" onclick={() => resume(h.id)} title={h.title}>
              <span class="t">{h.title}</span><span class="faint">{relTime(h.updatedAt)}</span>
            </button>
          {:else}
            <div class="faint small">{loading ? "Loading…" : "No history yet."}</div>
          {/each}
          <button class="link ghost" onclick={() => (showAll = true)}>All history</button>
        {/if}
      {/if}
    </div>
  {/if}
</div>

{#if showAll && profile}
  <HistoryDialog {project} profileId={config.selectedProfileId} onpick={resume} onclose={() => (showAll = false)} />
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
  .body { padding: 0 8px 8px; display: flex; flex-direction: column; gap: 2px; }
  .actions { display: flex; gap: 6px; margin: 2px 0 6px; }
  .actions button { flex: 1; padding: 3px; }
  .hist { display: flex; justify-content: space-between; gap: 8px; padding: 3px 4px; text-align: left; font-size: 12px; }
  .t { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .small { font-size: 12px; }
  .link { color: var(--accent); text-align: left; padding: 3px 4px; font-size: 12px; }
</style>
