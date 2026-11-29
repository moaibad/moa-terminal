<script lang="ts">
  import { reconnect } from "./reconnect";
  import { connection } from "./store.svelte";
</script>

{#if connection.status === "disconnected"}
  <div class="banner">
    {#if connection.stopped}
      <span>The daemon is stopped; its sessions have ended.</span>
      <button class="ghost link" onclick={() => void reconnect()}>Start</button>
    {:else}
      <span>Lost connection to the daemon. {connection.error}</span>
      <button class="ghost link" onclick={() => void reconnect()}>Reconnect</button>
    {/if}
  </div>
{/if}

<style>
  .banner { display: flex; justify-content: space-between; align-items: center; gap: 10px; padding: 6px 12px; background: var(--warning-bg); color: var(--warning); flex: none; }
  .link { color: var(--warning); text-decoration: underline; padding: 0; }
</style>
