<script lang="ts">
  import { config } from "../profiles/store.svelte";
  import ProjectItem from "./ProjectItem.svelte";

  let expandedId = $state(localStorage.getItem("moa.expandedProject") ?? "");

  function toggle(id: string) {
    expandedId = expandedId === id ? "" : id;
    localStorage.setItem("moa.expandedProject", expandedId);
  }
</script>

<div class="list">
  {#each config.snap?.projects ?? [] as p (p.id)}
    <ProjectItem project={p} expanded={expandedId === p.id} ontoggle={() => toggle(p.id)} />
  {:else}
    <div class="faint empty">
      Belum ada proyek. Tambahkan di <span class="mono">config.json</span>, lalu klik Muat ulang.
    </div>
  {/each}
</div>

<style>
  .list { display: flex; flex-direction: column; gap: 2px; }
  .empty { font-size: 12px; padding: 4px; line-height: 1.5; }
</style>
