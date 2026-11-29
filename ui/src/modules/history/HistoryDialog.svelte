<script lang="ts">
  import Dialog from "../../core/ui/Dialog.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import type { Profile, Project } from "../../core/types";
  import { listAllHistory, type ProfileEntry } from "./api";
  import HistoryRow from "./HistoryRow.svelte";

  let { project, profiles, onpick, onchanged, onclose }: {
    project: Project;
    profiles: Profile[];
    onpick: (id: string, profile: Profile) => void;
    onchanged: () => void;
    onclose: () => void;
  } = $props();

  let query = $state("");
  let items = $state<ProfileEntry[]>([]);
  let loading = $state(true);
  let error = $state("");
  let reloads = $state(0);

  $effect(() => {
    const q = query;
    void reloads;
    loading = true;
    // A slower answer for an older filter must not replace a newer one.
    let live = true;
    const t = setTimeout(async () => {
      try {
        const r = await listAllHistory(project.id, profiles, 200, q);
        if (!live) return;
        items = r;
        error = "";
      } catch (e) {
        if (live) error = e instanceof Error ? e.message : String(e);
      } finally {
        if (live) loading = false;
      }
    }, 150);
    return () => {
      live = false;
      clearTimeout(t);
    };
  });

  function changed() {
    reloads++;
    onchanged();
  }
</script>

<Dialog title={`History · ${project.name}`} {onclose} wide>
  <input class="filter" placeholder="Filter by title" bind:value={query} />
  {#if error}<div class="err">{error}</div>{/if}
  <div class="list">
    {#each items as h (h.profile.id + h.entry.id)}
      <HistoryRow entry={h.entry} {project} profile={h.profile} onpick={(id) => onpick(id, h.profile)} onchanged={changed} />
    {:else}
      {#if loading}<Spinner size={24} label="Loading history" center />{:else}<div class="faint pad">No history.</div>{/if}
    {/each}
  </div>
</Dialog>

<style>
  .filter { width: 100%; margin-bottom: 8px; }
  .list { display: flex; flex-direction: column; max-height: 50vh; overflow: auto; }
  .err { color: var(--danger); margin-bottom: 6px; }
  .pad { padding: 8px; }
</style>
