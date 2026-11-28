<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import Dialog from "../../core/ui/Dialog.svelte";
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
  <button class="ghost side" title={layout.sidebarCollapsed ? "Show sidebar (Ctrl+Shift+B)" : "Hide sidebar (Ctrl+Shift+B)"} onclick={toggleSidebar}>
    <Icon name="sidebar" size={15} />
  </button>
  <div class="tabs">
    {#each tabs.sessions as s (s.id)}
      <div class="tab" class:active={s.id === tabs.activeId} class:exited={s.state === "exited"}>
        <button class="ghost label" onclick={() => activate(s.id)} title={s.name ? `${s.name}\n${s.title}` : s.title}>
          {#if s.state === "exited"}<Icon name="circle-check" size={13} />{/if}
          <span class="chip p-{s.provider}">{profileName(s)}</span>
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
  .bar { display: flex; align-items: center; height: 36px; flex: none; background: var(--bg-1); border-bottom: 1px solid var(--border); }
  .side { padding: 4px 8px; margin: 0 4px; color: var(--text-2); }
  .tabs { flex: 1; display: flex; overflow-x: auto; height: 100%; min-width: 0; }
  .tab { display: flex; align-items: center; border-right: 1px solid var(--border); max-width: 240px; }
  .tab.active { background: var(--bg); box-shadow: inset 0 -2px 0 var(--accent); }
  .label { border: 0; padding: 0 6px 0 12px; height: 100%; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: var(--text-2); display: flex; gap: 5px; align-items: center; }
  .active .label { color: var(--text); }
  .exited .label { color: var(--text-3); }
  .name { overflow: hidden; text-overflow: ellipsis; }
  .chip { flex: none; font-size: 10.5px; line-height: 1; padding: 3px 5px; border-radius: 4px; background: var(--bg-2); color: var(--text-2); }
  .chip.p-claude { color: var(--p-claude); }
  .chip.p-agy { color: var(--p-agy); }
  .chip.p-opencode { color: var(--p-opencode); }
  .exited .chip { color: var(--text-3); }
  .x { border: 0; padding: 2px 6px; margin-right: 4px; color: var(--text-3); }
</style>
