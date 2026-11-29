<script lang="ts">
  // The model chip in the chat bar. A pick is drafted, then Apply restarts
  // the tab with --model, or switches it in place for an agent whose resumed
  // conversation keeps its model (see restart.ts). The effort has its own chip; a
  // new model keeps the tab's effort only if it takes it.
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import type { Session } from "../../core/types";
  import { canonical, effortForModel } from "./efforts";
  import { applyPick, restartNote, restartState, switchInPlace } from "./restart";
  import { loadModels, modelLabel, models } from "./store.svelte";

  let { session }: { session: Session } = $props();

  let open = $state(false);
  let query = $state("");
  let draft = $state("");
  let root = $state<HTMLDivElement>();
  let search = $state<HTMLInputElement>();
  let switching = $state(false);
  let failed = $state("");

  const list = $derived(models.lists[session.profileId]);
  const restart = $derived(restartState(session, true));
  // An older pick may name a model's variant; the list names the model.
  const current = $derived(canonical(list, session.model ?? "", session.effort ?? ""));
  // In place there is no "Default" to go back to: the agent's picker names a model.
  const changed = $derived(draft !== current.model && !(restart.inPlace && draft === ""));
  const label = $derived(modelLabel(session.profileId, session.model ?? "", session.modelName));
  const shown = $derived.by(() => {
    const q = query.trim().toLowerCase();
    const ms = list?.models ?? [];
    return q ? ms.filter((m) => m.id.toLowerCase().includes(q) || m.name.toLowerCase().includes(q)) : ms;
  });

  function toggle() {
    open = !open;
    if (open) {
      query = "";
      failed = "";
      draft = current.model;
      loadModels(session.profileId);
      queueMicrotask(() => search?.focus());
    }
  }

  async function apply() {
    if (!changed || restart.blocked || switching) return;
    const effort = effortForModel(list, draft, current.effort);
    if (!restart.inPlace) {
      open = false;
      applyPick(session, restart.started, draft, effort);
      return;
    }
    // Stays open until the agent confirms, so a refusal shows here.
    switching = true;
    failed = "";
    try {
      await switchInPlace(session, draft, effort);
      open = false;
    } catch (e) {
      failed = e instanceof Error ? e.message : String(e);
    } finally {
      switching = false;
    }
  }

  function onwindowclick(e: MouseEvent) {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && open && (open = false)} />

<div class="wrap" bind:this={root}>
  <button class="ghost chip" onclick={toggle} title={label} aria-expanded={open}>
    <ProviderLogo provider={session.provider} size={12} /><span class="label">{label}</span><Icon name="chevron-down" size={11} />
  </button>
  {#if open}
    <div class="pop">
      {#if (list?.models.length ?? 0) > 10}
        <input bind:this={search} class="search" placeholder="Search models" bind:value={query} />
      {/if}
      <div class="list">
        {#if !query && !restart.inPlace}
          <button class="ghost opt" class:on={draft === ""} onclick={() => (draft = "")}>
            <span>Default</span><span class="faint">the agent's own setting</span>
          </button>
        {/if}
        {#each shown as m (m.id)}
          <button class="ghost opt" class:on={draft === m.id} onclick={() => (draft = m.id)} title={m.id}>
            <span>{m.name}</span>{#if m.name !== m.id}<span class="faint id">{m.id}</span>{/if}
          </button>
        {/each}
        {#if list?.loading}
          <div class="note"><Spinner size={14} label="Loading models" /></div>
        {:else if list?.error}
          <div class="err note">{list.error}</div>
        {:else if query && !shown.length}
          <div class="faint note">No model matches.</div>
        {/if}
      </div>
      <div class="foot">
        {#if failed}
          <span class="err">{failed}</span>
        {:else}
          <span class="faint">{switching ? "Switching in the agent's own model picker…" : restartNote(restart)}</span>
        {/if}
        <button class="primary" disabled={!changed || !!restart.blocked || switching} onclick={() => void apply()}>
          {#if switching}<Icon name="loader" size={12} spin />{/if}Apply
        </button>
      </div>
    </div>
  {/if}
</div>

<style>
  /* Shrinks first with the chat bar (the Browser pane can take most of the
     window): the name ends in an ellipsis, and a narrow bar shows only the
     agent's logo (the name is in the picker and the title). */
  .wrap { position: relative; min-width: 52px; flex: 0 3 auto; }
  .chip { display: flex; align-items: center; gap: 5px; padding: 3px 9px; font-size: 12px; color: var(--text); background: var(--bg-1); border: 1px solid var(--border); border-radius: 8px; white-space: nowrap; max-width: min(260px, 100%); min-width: 0; overflow: hidden; }
  .label { overflow: hidden; text-overflow: ellipsis; min-width: 0; }
  .chip :global(svg), .chip :global(img) { flex: none; }
  @container chatbar (max-width: 460px) {
    .label { display: none; }
  }
  .chip:hover { background: var(--bg-2); border-color: var(--border-strong); }
  .pop {
    position: absolute; bottom: calc(100% + 8px); left: 0; z-index: 40; width: 340px; display: flex; flex-direction: column; gap: 6px;
    padding: var(--menu-pad); background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); box-shadow: var(--pop-shadow);
  }
  .search { width: 100%; }
  .list { display: flex; flex-direction: column; gap: 1px; max-height: 280px; overflow: auto; }
  .opt { display: flex; justify-content: space-between; gap: 10px; text-align: left; padding: 5px 8px; font-size: 12.5px; border-radius: var(--menu-item-radius); }
  .opt.on { background: var(--accent-bg); color: var(--text); }
  .id { font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .note { padding: 6px 8px; font-size: 12px; display: flex; gap: 6px; align-items: center; }
  .err { color: var(--danger); }
  .foot { display: flex; align-items: center; justify-content: space-between; gap: 10px; font-size: 11.5px; border-top: 1px solid var(--border); padding-top: 6px; }
  .foot button { display: flex; align-items: center; gap: 5px; padding: 3px 12px; flex: none; }
</style>
