<script lang="ts">
  // Title bar chip for the daemon this window talks to: whether it runs, and
  // the way to stop it (every session ends, so it asks first) or start it
  // again. Stopping uses the daemon's own shutdown, which ends the agents
  // before it exits; nothing is killed from outside.
  import Dialog from "../../core/ui/Dialog.svelte";
  import { tabs } from "../tabs/store.svelte";
  import { reconnect } from "./reconnect";
  import { connection, stopDaemon } from "./store.svelte";

  const running = $derived(tabs.sessions.filter((s) => s.state === "running").length);
  let asking = $state(false);
  let busy = $state(false);
  let failed = $state("");

  const label = $derived(
    connection.status === "connected" ? "daemon" : connection.status === "connecting" ? "daemon starting" : "daemon stopped",
  );
  const tip = $derived.by(() => {
    if (connection.status === "connecting") return "Connecting to the daemon…";
    if (connection.status === "disconnected") return connection.stopped ? "The daemon is stopped. Click to start it." : "Not connected to the daemon. Click to reconnect.";
    const v = connection.version ? ` · moa ${connection.version}` : "";
    return `Daemon running${connection.dev ? " (dev)" : ""}${v}\nClick to stop it`;
  });

  function onclick() {
    if (busy || connection.status === "connecting") return;
    if (connection.status === "connected") {
      failed = "";
      asking = true;
    }
    else void start();
  }

  async function start() {
    busy = true;
    try {
      await reconnect();
    } finally {
      busy = false;
    }
  }

  async function stop() {
    busy = true;
    try {
      await stopDaemon();
      asking = false;
    } catch (e) {
      failed = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }
</script>

<button class="chip" class:up={connection.status === "connected"} class:down={connection.status === "disconnected"} title={tip} disabled={busy} {onclick}>
  <span class="dot"></span>{label}
</button>

{#if asking}
  <!-- Rendered inside the title bar: without this the backdrop would inherit
       its drag region and a click on it would move the window. -->
  <div class="nodrag">
    <Dialog title="Stop the daemon?" onclose={() => (asking = false)}>
      {#if running}
        <p>{running} running {running === 1 ? "session ends" : "sessions end"}: their agents and terminals are stopped.</p>
      {:else}
        <p>No session is running.</p>
      {/if}
      <p>Conversations stay in history and can be resumed. The window stays open; start the daemon again from this chip.</p>
      {#if failed}<p class="err">The daemon did not stop: {failed}</p>{/if}
      {#snippet actions()}
        <button class="ghost" onclick={() => (asking = false)}>Cancel</button>
        <button class="danger" disabled={busy} onclick={() => void stop()}>Stop daemon</button>
      {/snippet}
    </Dialog>
  </div>
{/if}

<style>
  .chip { flex: none; display: flex; align-items: center; gap: 6px; padding: 3px 10px; border-radius: 999px; border: 1px solid var(--border); background: transparent; font-size: 12px; color: var(--text-2); white-space: nowrap; }
  .chip:hover:not(:disabled) { background: var(--bg-3); }
  .dot { width: 6px; height: 6px; border-radius: 50%; background: var(--warning); }
  .up .dot { background: var(--success); }
  .down .dot { background: var(--text-3); }
  .down { color: var(--text); }
  .nodrag { --wails-draggable: no-drag; }
  p { margin: 0 0 8px; }
  .err { color: var(--danger); }
</style>
