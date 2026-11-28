<script lang="ts">
  import Dialog from "../../core/ui/Dialog.svelte";
  import type { HistoryEntry, Project } from "../../core/types";
  import { listHistory, relTime } from "./api";

  let { project, profileId, onpick, onclose }: {
    project: Project;
    profileId: string;
    onpick: (id: string) => void;
    onclose: () => void;
  } = $props();

  let query = $state("");
  let items = $state<HistoryEntry[]>([]);
  let loading = $state(true);
  let error = $state("");

  $effect(() => {
    const q = query;
    loading = true;
    const t = setTimeout(async () => {
      try {
        items = await listHistory(project.id, profileId, 200, q);
        error = "";
      } catch (e) {
        error = e instanceof Error ? e.message : String(e);
      } finally {
        loading = false;
      }
    }, 150);
    return () => clearTimeout(t);
  });
</script>

<Dialog title={`Riwayat · ${project.name}`} {onclose} wide>
  <input class="filter" placeholder="Filter judul" bind:value={query} />
  {#if error}<div class="err">{error}</div>{/if}
  <div class="list">
    {#each items as h (h.id)}
      <button class="item ghost" onclick={() => onpick(h.id)}>
        <span class="t">{h.title}</span>
        <span class="faint">{relTime(h.updatedAt)}</span>
      </button>
    {:else}
      <div class="faint pad">{loading ? "Memuat…" : "Tidak ada riwayat."}</div>
    {/each}
  </div>
</Dialog>

<style>
  .filter { width: 100%; margin-bottom: 8px; }
  .list { display: flex; flex-direction: column; max-height: 50vh; overflow: auto; }
  .item { display: flex; justify-content: space-between; gap: 12px; text-align: left; padding: 6px 8px; }
  .t { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--text); }
  .err { color: var(--danger); margin-bottom: 6px; }
  .pad { padding: 8px; }
</style>
