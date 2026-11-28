<script lang="ts">
  import { config, selectProfile } from "./store.svelte";
</script>

<label class="picker">
  <span class="faint">Profile</span>
  <select value={config.selectedProfileId} onchange={(e) => selectProfile(e.currentTarget.value)}>
    {#each config.snap?.profiles ?? [] as p (p.id)}
      <option value={p.id}>{p.name}</option>
    {/each}
  </select>
</label>

<style>
  .picker { display: flex; flex-direction: column; gap: 4px; }
  select { width: 100%; }
</style>
