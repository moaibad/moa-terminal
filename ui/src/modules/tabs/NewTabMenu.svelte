<script lang="ts">
  // The tab bar's "+": a new agent session (project, then provider) or a
  // plain terminal (a project's folder, or the home folder) for commands
  // like `npm run dev`.
  import Icon from "../../core/ui/Icon.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import type { Profile, Project } from "../../core/types";
  import { config } from "../profiles/store.svelte";
  import { openSession, openTerminal, tabs } from "./store.svelte";

  let open = $state(false);
  let root = $state<HTMLDivElement>();

  const profiles = $derived(config.snap?.profiles ?? []);
  const projects = $derived((config.snap?.projects ?? []).filter((p) => !p.missing));
  // A terminal in moa's scratch folder is of no use: "Home folder" instead.
  const folders = $derived(projects.filter((p) => !p.scratch));

  function session(p: Project, pr: Profile) {
    open = false;
    void openSession(p.id, pr.id, "new");
  }

  function terminal(projectId = "") {
    open = false;
    void openTerminal(projectId);
  }

  function onwindowclick(e: MouseEvent) {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && (open = false)} />

<div class="new" bind:this={root}>
  <button class="ghost plus" class:on={open} title="New session or terminal" aria-label="New session or terminal" aria-haspopup="menu" aria-expanded={open} disabled={tabs.busyCreate} onclick={() => (open = !open)}>
    <Icon name="plus" size={15} />
  </button>
  {#if open}
    <div class="menu moa-pop" role="menu">
      <div class="head">New session</div>
      {#each projects as p (p.id)}
        <div class="row">
          <span class="name" class:scratch={p.scratch} title={p.dir}>{p.name}</span>
          <span class="pvs">
            {#each profiles as pr (pr.id)}
              <button class="ghost pv" role="menuitem" title={`New ${pr.name} session in ${p.name}`} onclick={() => session(p, pr)}>
                <ProviderLogo provider={pr.provider} size={14} />
              </button>
            {/each}
          </span>
        </div>
      {:else}
        <div class="faint small">No projects yet.</div>
      {/each}
      <div class="sep"></div>
      <div class="head">Terminal</div>
      <button class="ghost item" role="menuitem" title="A terminal in your home folder" onclick={() => terminal()}>
        <ProviderLogo provider="shell" size={14} /><span class="name">Home folder</span>
      </button>
      {#each folders as p (p.id)}
        <button class="ghost item" role="menuitem" title={`A terminal in ${p.dir}`} onclick={() => terminal(p.id)}>
          <ProviderLogo provider="shell" size={14} /><span class="name">{p.name}</span>
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .new { position: relative; flex: none; display: flex; align-items: center; --wails-draggable: no-drag; }
  .plus { display: flex; padding: 5px; margin: 0 4px; border: 0; color: var(--text-2); border-radius: var(--radius); }
  .plus:hover, .plus.on { color: var(--text); background: var(--bg-2); }
  .menu {
    position: absolute; left: 0; top: calc(100% + 4px); z-index: 30; width: 250px; max-height: 420px; overflow: auto;
    display: flex; flex-direction: column; gap: 2px; padding: var(--menu-pad);
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); box-shadow: var(--pop-shadow);
  }
  .head { font-size: 11px; color: var(--text-3); padding: 4px 6px 2px; text-transform: uppercase; letter-spacing: 0.04em; }
  .row, .item { display: flex; align-items: center; gap: 8px; padding: 5px 8px; border-radius: var(--menu-item-radius); min-height: 30px; }
  .row:hover, .item:hover { background: var(--bg-3); }
  .item { border: 0; text-align: left; color: var(--text); }
  .name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 13px; }
  .scratch { font-style: italic; color: var(--text-2); }
  .pvs { display: flex; gap: 2px; flex: none; }
  .pv { display: flex; padding: 4px; border: 0; color: var(--text-2); }
  .pv:hover { color: var(--text); background: transparent; }
  .sep { height: 1px; background: var(--border); margin: 5px 2px; }
  .small { font-size: 12px; padding: 4px 6px; }
</style>
