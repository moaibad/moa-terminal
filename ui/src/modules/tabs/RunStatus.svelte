<script lang="ts">
  // Title bar chips: how many sessions run (hover lists them), and how many
  // wait on you. A click on "needs you" shows the first tab that waits.
  // Hidden while the daemon is not connected: the tabs are then stale.
  import { connection } from "../connection/store.svelte";
  import { config, profileById } from "../profiles/store.svelte";
  import { askKind } from "../prompts/store.svelte";
  import type { Session } from "../../core/types";
  import Icon from "../../core/ui/Icon.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import { activate, HOME_PROJECT, tabs } from "./store.svelte";

  const live = $derived(connection.status === "connected");
  const runningList = $derived(tabs.sessions.filter((s) => s.state === "running"));
  const running = $derived(live ? runningList.length : 0);
  const waiting = $derived(live ? runningList.filter((s) => askKind(s.id)) : []);

  function row(s: Session) {
    const shell = s.provider === "shell";
    return {
      id: s.id,
      title: shell ? "Terminal" : s.name || s.title || "New session",
      project: config.snap?.projects.find((p) => p.id === s.projectId)?.name ?? (s.projectId === HOME_PROJECT ? "Home" : "No project"),
      provider: s.provider,
      shell,
      profile: profileById(s.profileId)?.name ?? s.provider,
      needs: !!askKind(s.id),
    };
  }
  const rows = $derived(live ? runningList.map(row) : []);
  // Open by state, not CSS :hover: the Browser pane's native view would
  // cover the panel, and it only steps aside for menus in the DOM.
  let open = $state(false);
</script>

{#if running}
  <!-- Our own hover panel, not a title tooltip: WKWebView shows those late
       or not at all, and a click on a row goes to that tab. -->
  <span class="hover" role="presentation" onmouseenter={() => (open = true)} onmouseleave={() => (open = false)}>
    <span class="chip"><span class="dot"></span>{running} Running</span>
    {#if open}
    <div class="pop">
    <div class="panel" role="menu">
      <div class="head">{running} running {running === 1 ? "session" : "sessions"}</div>
      {#each rows as r (r.id)}
        <button class="ghost row" role="menuitem" onclick={() => { open = false; activate(r.id); }}>
          <span class="logo">
            {#if r.shell}<Icon name="terminal" size={13} />{:else}<ProviderLogo provider={r.provider} size={13} title={r.profile} />{/if}
          </span>
          <span class="title">{r.title}</span>
          <span class="meta">{r.project}</span>
          {#if r.needs}<span class="needs-tag">needs you</span>{/if}
        </button>
      {/each}
    </div>
    </div>
    {/if}
  </span>
{/if}
{#if waiting.length}
  <button class="chip needs" title="Show the tab that waits for you" onclick={() => activate(waiting[0].id)}>
    {waiting.length} Needs You
  </button>
{/if}

<style>
  .hover { position: relative; display: flex; }
  /* The wrapper's padding-top bridges the gap so the pointer can travel
     into the panel. */
  .pop { position: absolute; top: 100%; right: 0; z-index: 40; padding-top: 6px; }
  /* Its own box (not a pseudo-element behind the wrapper): the Browser pane
     cuts its hole to this box and its rounded corners. */
  .panel {
    display: flex; flex-direction: column; gap: 2px; min-width: 240px; max-width: 360px; padding: var(--menu-pad);
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); box-shadow: var(--pop-shadow);
  }
  .head { padding: 2px 6px 4px; font-size: 11px; color: var(--text-3); }
  .logo { flex: none; display: flex; color: var(--text-2); }
  .row { display: flex; align-items: center; gap: 8px; width: 100%; padding: 6px 8px; text-align: left; border-radius: var(--menu-item-radius); }
  .row:hover { background: var(--bg-3); }
  .title { color: var(--text); font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .meta { flex: none; color: var(--text-3); font-size: 11px; white-space: nowrap; margin-left: auto; }
  .needs-tag { flex: none; font-size: 11px; color: var(--warning); }
  .chip { flex: none; display: flex; align-items: center; gap: 6px; padding: 3px 10px; border-radius: 999px; border: 1px solid var(--border); font-size: 12px; color: var(--text-2); white-space: nowrap; }
  .dot { width: 6px; height: 6px; border-radius: 50%; background: var(--accent); }
  .needs { border-color: transparent; background: var(--bg-3); color: var(--text); font-weight: 600; }
  .needs:hover { background: var(--bg-3); filter: brightness(1.15); }
</style>
