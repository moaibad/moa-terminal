<script lang="ts">
  import Dialog from "../../core/ui/Dialog.svelte";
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
    const t = setTimeout(async () => {
      try {
        items = await listAllHistory(project.id, profiles, 200, q);
        error = "";
      } catch (e) {
        error = e instanceof Error ? e.message : String(e);
      } finally {
        loading = false;
      }
    }, 150);
    return () => clearTimeout(t);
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
      <div class="faint pad">{loading ? "Loading…" : "No history."}</div>
    {/each}
  </div>
</Dialog>

<style>
  .filter { width: 100%; margin-bottom: 8px; }
  .list { display: flex; flex-direction: column; max-height: 50vh; overflow: auto; }
  .err { color: var(--danger); margin-bottom: 6px; }
  .pad { padding: 8px; }
</style>
