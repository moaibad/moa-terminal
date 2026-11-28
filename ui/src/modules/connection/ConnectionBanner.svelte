<script lang="ts">
  import { terminals } from "../terminal/terminal";
  import { connect, connection } from "./store.svelte";

  async function retry() {
    await connect();
    if (connection.status === "connected") terminals.reconnectAll();
  }
</script>

{#if connection.status === "disconnected"}
  <div class="banner">
    <span>Lost connection to the daemon. {connection.error}</span>
    <button class="ghost link" onclick={() => void retry()}>Reconnect</button>
  </div>
{/if}

<style>
  .banner { display: flex; justify-content: space-between; align-items: center; gap: 10px; padding: 6px 12px; background: var(--warning-bg); color: var(--warning); flex: none; }
  .link { color: var(--warning); text-decoration: underline; padding: 0; }
</style>
