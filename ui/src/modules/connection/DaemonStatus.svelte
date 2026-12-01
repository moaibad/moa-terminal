<script lang="ts">
  // Title bar chip for the daemon this window talks to. Hovering it offers
  // Restart and Stop (every session ends either way, so both ask first);
  // when it isn't running, a click starts it again. Both use the daemon's own
  // shutdown, which ends the agents before it exits: nothing is killed from
  // outside.
  import Dialog from "../../core/ui/Dialog.svelte";
  import Icon from "../../core/ui/Icon.svelte";
  import { tabs } from "../tabs/store.svelte";
  import { reconnect, restartDaemon } from "./reconnect";
  import { connection, stopDaemon } from "./store.svelte";

  const running = $derived(tabs.sessions.filter((s) => s.state === "running").length);
  let asking = $state<"stop" | "restart" | null>(null);
  let busy = $state(false);
  let failed = $state("");
  // Open by state, not CSS :hover: the Browser pane's native view would
  // cover the menu, and it only steps aside for menus in the DOM.
  let open = $state(false);

  const up = $derived(connection.status === "connected");
  const down = $derived(connection.status === "disconnected");
  const lost = $derived(down && !connection.stopped);
  const label = $derived(
    busy && asking === "restart"
      ? "Daemon Restarting"
      : up
        ? "Daemon"
        : connection.status === "connecting"
          ? "Daemon Starting"
          : lost
            ? "Connection Lost"
            : "Daemon Stopped",
  );
  const tip = $derived.by(() => {
    if (connection.status === "connecting") return "Connecting to the daemon…";
    if (!up) return connection.stopped ? "The daemon is stopped. Click to start it." : "Not connected to the daemon. Click to reconnect.";
    return "";
  });
  const about = $derived(`Running${connection.dev ? " (dev)" : ""}${connection.version ? ` · moa ${connection.version}` : ""}`);

  function ask(what: "stop" | "restart") {
    failed = "";
    asking = what;
    open = false;
  }

  async function start() {
    if (busy) return;
    open = false;
    busy = true;
    try {
      await reconnect();
    } finally {
      busy = false;
    }
  }

  async function confirm() {
    busy = true;
    try {
      if (asking === "restart") await restartDaemon();
      else await stopDaemon();
      asking = null;
    } catch (e) {
      failed = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }
</script>

<!-- Our own hover menu, not a title tooltip: WKWebView shows those late or
     not at all (as the Running chip next to it). -->
<span class="hover" role="presentation" onmouseenter={() => (open = true)} onmouseleave={() => (open = false)}>
  {#if down}
    <button class="split-chip" class:lost title={tip} disabled={busy} onclick={() => void start()}>
      <span class="split-label">
        {#if lost}<Icon name="alert" size={13} />{:else}<span class="dot"></span>{/if}{label}
      </span>
      <span class="split-btn">
        <Icon name={lost ? "refresh" : "play"} size={11} />{lost ? "Reconnect" : "Start"}
      </span>
    </button>
  {:else}
    <button class="chip" class:up title={tip} disabled={busy}>
      <span class="dot"></span>{label}
    </button>
  {/if}
  {#if open && up && !busy}
    <div class="pop">
      <div class="panel" role="menu">
        <div class="head">{about}</div>
        <button class="ghost row" role="menuitem" onclick={() => ask("restart")}><Icon name="refresh" size={14} /> Restart Daemon</button>
        <button class="ghost row danger-text" role="menuitem" onclick={() => ask("stop")}><Icon name="stop" size={14} /> Stop Daemon</button>
      </div>
    </div>
  {:else if open && down && !busy}
    <div class="pop">
      <div class="panel info moa-pop" role="status">
        {#if lost}
          <div class="note">Lost connection to the daemon.</div>
          {#if connection.error}<div class="detail">{connection.error}</div>{/if}
        {:else}
          <div class="note">The daemon is stopped; its sessions have ended.</div>
        {/if}
      </div>
    </div>
  {/if}
</span>

{#if asking}
  <!-- Rendered inside the title bar: without this the backdrop would inherit
       its drag region and a click on it would move the window. -->
  <div class="nodrag">
    <Dialog title={asking === "restart" ? "Restart the daemon?" : "Stop the daemon?"} onclose={() => !busy && (asking = null)}>
      {#if running}
        <p>{running} running {running === 1 ? "session ends" : "sessions end"}: their agents and terminals are stopped.</p>
      {:else}
        <p>No session is running.</p>
      {/if}
      {#if asking === "restart"}
        <p>Conversations stay in history and can be resumed. A new daemon starts right away, from the installed build.</p>
      {:else}
        <p>Conversations stay in history and can be resumed. The window stays open; start the daemon again from this chip.</p>
      {/if}
      {#if failed}<p class="err">{asking === "restart" ? "The daemon did not restart" : "The daemon did not stop"}: {failed}</p>{/if}
      {#snippet actions()}
        <button class="ghost" disabled={busy} onclick={() => (asking = null)}>Cancel</button>
        <button class="danger" disabled={busy} onclick={() => void confirm()}>
          {#if busy}<Icon name="loader" size={13} spin />{/if}
          {asking === "restart" ? "Restart Daemon" : "Stop Daemon"}
        </button>
      {/snippet}
    </Dialog>
  </div>
{/if}

<style>
  .hover { position: relative; display: flex; }
  /* The wrapper's padding-top bridges the gap so the pointer can travel
     into the menu. */
  .pop { position: absolute; top: 100%; right: 0; z-index: 40; padding-top: 6px; }
  /* Its own box (not a pseudo-element behind the wrapper): the Browser pane
     cuts its hole to this box and its rounded corners. */
  .panel {
    display: flex; flex-direction: column; gap: 2px; min-width: 190px; padding: var(--menu-pad);
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); box-shadow: var(--pop-shadow);
  }
  .head { padding: 2px 6px 4px; font-size: 11px; color: var(--text-3); white-space: nowrap; }
  .row { display: flex; align-items: center; gap: 8px; width: 100%; padding: 7px 8px; text-align: left; border-radius: var(--menu-item-radius); font-size: 12.5px; color: var(--text); }
  .row:hover { background: var(--bg-3); }
  .danger-text { color: var(--danger); }
  .chip { flex: none; display: flex; align-items: center; gap: 6px; padding: 3px 10px; border-radius: 999px; border: 1px solid var(--border); background: transparent; font-size: 12px; color: var(--text-2); white-space: nowrap; }
  .chip:hover:not(:disabled) { background: var(--bg-3); }
  .up { cursor: default; }
  .dot { width: 6px; height: 6px; border-radius: 50%; background: var(--warning); }
  .up .dot { background: var(--success); }
  .split-chip {
    flex: none; display: inline-flex; align-items: center; gap: 8px; padding: 2px 2px 2px 10px; border-radius: 999px;
    border: 1px solid var(--border-strong); background: var(--bg-1); font-size: 12px; color: var(--text-2); white-space: nowrap;
  }
  .split-chip:hover:not(:disabled) { background: var(--bg-2); }
  .split-chip .dot { background: var(--text-3); }
  .split-label { display: inline-flex; align-items: center; gap: 6px; }
  .split-btn {
    display: inline-flex; align-items: center; gap: 4px; padding: 2px 9px; border-radius: 999px;
    background: var(--primary-bg); color: var(--primary-fg); font-size: 11.5px; font-weight: 600;
  }
  .split-chip:hover:not(:disabled) .split-btn { filter: brightness(0.9); }
  .split-chip.lost {
    border-color: color-mix(in srgb, var(--warning) 42%, var(--border));
    background: color-mix(in srgb, var(--warning) 10%, var(--bg-1));
    color: var(--warning);
  }
  .split-chip.lost:hover:not(:disabled) { background: color-mix(in srgb, var(--warning) 16%, var(--bg-1)); }
  .split-chip.lost .split-btn { background: var(--warning); color: var(--primary-fg); }
  .info { min-width: 220px; max-width: 300px; padding: 8px 10px; gap: 4px; }
  .note { font-size: 12px; color: var(--text); }
  .detail { font-size: 11.5px; color: var(--text-3); word-break: break-word; }
  .nodrag { --wails-draggable: no-drag; }
  p { margin: 0 0 8px; }
  .err { color: var(--danger); }
  .danger :global(svg) { margin-right: 4px; }
</style>
