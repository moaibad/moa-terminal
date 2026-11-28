<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import Dialog from "../../core/ui/Dialog.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import type { Session } from "../../core/types";
  import ViewToggle from "../layout/ViewToggle.svelte";
  import { layout, toggleSidebar } from "../layout/store.svelte";
  import { config, profileById } from "../profiles/store.svelte";
  import { activate, closeSession, tabs } from "./store.svelte";

  let confirming = $state<Session | null>(null);

  // The profile sits in its own chip, so the label is the conversation name
  // or, before it has one, the project.
  function profileName(s: Session) {
    return profileById(s.profileId)?.name ?? s.provider;
  }
  function label(s: Session) {
    return s.name || config.snap?.projects.find((p) => p.id === s.projectId)?.name || s.title;
  }

  function askClose(s: Session) {
    if (s.state === "running") confirming = s;
    else void closeSession(s.id);
  }
</script>

<div class="bar">
  <!-- An open sidebar has its own hide button next to the wordmark. -->
  {#if layout.sidebarCollapsed}
    <button class="ghost side" title="Show sidebar (Ctrl+Shift+B)" aria-label="Show sidebar" onclick={toggleSidebar}>
      <Icon name="sidebar" size={15} />
    </button>
  {/if}
  <div class="tabs">
    {#each tabs.sessions as s (s.id)}
      <div class="tab" class:active={s.id === tabs.activeId} class:exited={s.state === "exited"}>
        <button class="ghost label" onclick={() => activate(s.id)} title={`${profileName(s)} · ${s.name ? `${s.name}\n${s.title}` : s.title}`}>
          {#if s.state === "exited"}<Icon name="circle-check" size={13} />{/if}
          <ProviderLogo provider={s.provider} size={14} />
          <span class="name">{label(s)}</span>
        </button>
        <button class="ghost x" title="Close" onclick={() => askClose(s)}><Icon name="x" size={12} /></button>
      </div>
    {/each}
  </div>
  <ViewToggle />
</div>

{#if confirming}
  {@const s = confirming}
  <Dialog title={`Close ${s.name || s.title}?`} onclose={() => (confirming = null)}>
    The agent is still running and will be stopped. The conversation is saved and can be resumed from history.
    {#snippet actions()}
      <button onclick={() => (confirming = null)}>Cancel</button>
      <button class="danger" onclick={() => { const id = s.id; confirming = null; void closeSession(id); }}>Close</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .bar { display: flex; align-items: center; height: 40px; flex: none; background: var(--tabbar-bg); border-bottom: 1px solid var(--border); }
  .side { padding: 4px 8px; margin: 0 4px; color: var(--text-2); }
  .tabs { flex: 1; display: flex; gap: var(--tab-gap); overflow-x: auto; height: 100%; min-width: 0; padding: var(--tabbar-pad); }
  .tab { display: flex; align-items: center; border-right: var(--tab-sep); border-radius: var(--tab-radius); margin: var(--tab-margin); max-width: 240px; }
  .tab:hover:not(.active) { background: var(--bg-2); }
  .tab.active { background: var(--tab-active-bg); box-shadow: var(--tab-active-shadow); }
  .label { border: 0; padding: 0 6px 0 12px; height: 100%; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: var(--text-2); display: flex; gap: 7px; align-items: center; }
  .active .label { color: var(--text); }
  .exited .label { color: var(--text-3); }
  .name { overflow: hidden; text-overflow: ellipsis; }
  .x { border: 0; padding: 2px 6px; margin-right: 4px; color: var(--text-3); }
</style>
