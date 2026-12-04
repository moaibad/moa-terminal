<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import Dialog from "../../core/ui/Dialog.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import type { Session } from "../../core/types";
  import ViewToggle from "../layout/ViewToggle.svelte";
  import { config, profileById } from "../profiles/store.svelte";
  import { titleBarPointerDown } from "../window/titlebar";
  import NewTabMenu from "./NewTabMenu.svelte";
  import BrowserToggle from "../browser/BrowserToggle.svelte";
  import CanvasToggle from "../canvas/CanvasToggle.svelte";
  import { activate, closeSession, HOME_PROJECT, moveTab, tabs } from "./store.svelte";

  let confirming = $state<Session | null>(null);
  // Dragging a tab to another place: the tab being dragged, and where a drop
  // would put it (before or after the tab under the pointer).
  let dragged = $state("");
  let dropAt = $state<{ id: string; before: boolean } | null>(null);

  function ondragstart(e: DragEvent, s: Session) {
    dragged = s.id;
    e.dataTransfer?.setData("text/plain", s.id);
    if (e.dataTransfer) e.dataTransfer.effectAllowed = "move";
  }

  function ondragover(e: DragEvent, s: Session) {
    if (!dragged) return;
    e.preventDefault();
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    dropAt = { id: s.id, before: e.clientX < r.left + r.width / 2 };
  }

  function ondrop(e: DragEvent) {
    e.preventDefault();
    if (dragged && dropAt) moveTab(dragged, dropAt.id, dropAt.before);
    dragEnd();
  }

  function dragEnd() {
    dragged = "";
    dropAt = null;
  }

  // The profile sits in its own chip, so the label is the conversation name
  // or, before it has one, the project.
  function profileName(s: Session) {
    return profileById(s.profileId)?.name ?? (s.provider === "shell" ? "Terminal" : s.provider);
  }
  function label(s: Session) {
    const project = config.snap?.projects.find((p) => p.id === s.projectId)?.name;
    // A plain terminal is named by its folder.
    if (s.provider === "shell") return project ?? (s.projectId === HOME_PROJECT ? "Home" : s.title);
    return s.name || project || s.title;
  }

  function askClose(s: Session) {
    if (s.state === "running") confirming = s;
    else void closeSession(s.id);
  }
</script>

<!-- Its empty part also moves the window, like the title bar above. -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="bar" onpointerdown={titleBarPointerDown}>
  <div class="tabs">
    {#each tabs.sessions as s (s.id)}
      <div
        class="tab"
        class:active={s.id === tabs.activeId}
        class:exited={s.state === "exited"}
        class:dragging={dragged === s.id}
        class:drop-before={dropAt?.id === s.id && dropAt.before && dragged !== s.id}
        class:drop-after={dropAt?.id === s.id && !dropAt.before && dragged !== s.id}
        draggable="true"
        role="tab"
        tabindex="-1"
        aria-selected={s.id === tabs.activeId}
        ondragstart={(e) => ondragstart(e, s)}
        ondragover={(e) => ondragover(e, s)}
        ondrop={ondrop}
        ondragend={dragEnd}
      >
        <button class="ghost label" onclick={() => activate(s.id)} title={`${profileName(s)} · ${s.name ? `${s.name}\n${s.title}` : s.title}`}>
          {#if s.state === "exited"}<Icon name="circle-check" size={13} />{/if}
          <ProviderLogo provider={s.provider} size={14} />
          <span class="name">{label(s)}</span>
        </button>
        <button class="ghost x" title="Close" onclick={() => askClose(s)}><Icon name="x" size={12} /></button>
      </div>
    {/each}
  </div>
  <!-- Outside the scrolling tabs, or its menu would be clipped. -->
  <NewTabMenu />
  <div class="fill"></div>
  <CanvasToggle />
  <BrowserToggle />
  <ViewToggle />
</div>

{#if confirming}
  {@const s = confirming}
  <Dialog title={`Close ${s.name || s.title}?`} onclose={() => (confirming = null)}>
    {#if s.provider === "shell"}
      The terminal is still running: whatever runs in it (a dev server, a build) will be stopped.
    {:else}
      The agent is still running and will be stopped. The conversation is saved and can be resumed from history.
    {/if}
    {#snippet actions()}
      <button onclick={() => (confirming = null)}>Cancel</button>
      <button class="danger" onclick={() => { const id = s.id; confirming = null; void closeSession(id); }}>Close</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  /* drag: the empty part of the bar moves the window (tabs and buttons opt out) */
  .bar { display: flex; align-items: center; height: 40px; flex: none; background: var(--tabbar-bg); border-bottom: 1px solid var(--border); --wails-draggable: drag; user-select: none; }
  .fill { flex: 1; align-self: stretch; }
  .tabs { flex: 0 1 auto; display: flex; gap: var(--tab-gap); overflow-x: auto; height: 100%; min-width: 0; padding: var(--tabbar-pad); }
  .tab { --wails-draggable: no-drag; display: flex; align-items: center; border-right: var(--tab-sep); border-radius: var(--tab-radius); margin: var(--tab-margin); max-width: 240px; }
  .tab:hover:not(.active) { background: var(--bg-2); }
  .tab.dragging { opacity: 0.45; }
  .tab.drop-before { box-shadow: inset 2px 0 0 var(--accent); }
  .tab.drop-after { box-shadow: inset -2px 0 0 var(--accent); }
  .tab.active { background: var(--tab-active-bg); box-shadow: var(--tab-active-shadow); }
  .label { border: 0; padding: 0 6px 0 12px; height: 100%; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: var(--text-2); display: flex; gap: 7px; align-items: center; }
  .active .label { color: var(--text); }
  .exited .label { color: var(--text-3); }
  .name { overflow: hidden; text-overflow: ellipsis; }
  /* flex: inline, the icon sat on the text baseline, below the label's middle. */
  .x { display: flex; align-items: center; justify-content: center; border: 0; padding: 4px; margin-right: 6px; color: var(--text-3); }
  /* One shape: the tab is highlighted as a whole, never its label or ×
     alone (the global button hover drew a second block inside it). */
  .label:hover, .x:hover { background: transparent; }
  .x:hover { color: var(--text); }
</style>
