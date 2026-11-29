<script lang="ts">
  // The effort chip in the chat bar, next to the model chip: the efforts the
  // tab's model takes, hidden when it takes none. A pick is drafted, then
  // Apply restarts the tab with --effort, like the model chip.
  import { untrack } from "svelte";
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import type { Session } from "../../core/types";
  import { canonical, effortLabel, effortsFor, hasDefaultEffort } from "./efforts";
  import { applyPick, restartNote, restartState } from "./restart";
  import { loadModels, models } from "./store.svelte";

  let { session }: { session: Session } = $props();

  let open = $state(false);
  let draft = $state("");
  let root = $state<HTMLDivElement>();

  // Whether the chip shows depends on the model's efforts, so the list is
  // needed up front (the daemon caches it; one load per profile). Untracked:
  // a failed load changes the list, which must not retry in a loop.
  $effect(() => {
    const id = session.profileId;
    untrack(() => loadModels(id));
  });

  const list = $derived(models.lists[session.profileId]);
  const loaded = $derived(!!list && !list.loading && !list.error);
  const restart = $derived(restartState(session));
  const current = $derived(canonical(list, session.model ?? "", session.effort ?? ""));
  const levels = $derived(effortsFor(list, current.model));
  const withDefault = $derived(hasDefaultEffort(list));
  // Until the list arrives, a tab launched with an effort still shows it.
  const shown = $derived(loaded ? levels.length > 0 : !!current.effort);
  const changed = $derived(draft !== current.effort);

  function toggle() {
    open = !open;
    if (open) {
      draft = current.effort;
      loadModels(session.profileId);
    }
  }

  function apply() {
    if (!changed || restart.blocked) return;
    open = false;
    applyPick(session, restart.started, current.model, draft);
  }

  function onwindowclick(e: MouseEvent) {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && open && (open = false)} />

{#if shown}
  <div class="wrap" bind:this={root}>
    <button class="ghost chip" onclick={toggle} title="Effort" aria-expanded={open}>
      <span class="label">{effortLabel(current.effort)}</span><Icon name="chevron-down" size={11} />
    </button>
    {#if open}
      <div class="pop">
        <div class="list">
          {#if withDefault}
            <button class="ghost opt" class:on={draft === ""} onclick={() => (draft = "")}>
              <span>Default</span><span class="faint">the agent's own setting</span>
            </button>
          {/if}
          {#each levels as e (e)}
            <button class="ghost opt" class:on={draft === e} onclick={() => (draft = e)}>{effortLabel(e)}</button>
          {/each}
          {#if list?.loading}
            <div class="note"><Spinner size={14} label="Loading efforts" /></div>
          {:else if list?.error}
            <div class="err note">{list.error}</div>
          {/if}
        </div>
        <div class="foot">
          <span class="faint">{restartNote(restart)}</span>
          <button class="primary" disabled={!changed || !!restart.blocked} onclick={apply}>Apply</button>
        </div>
      </div>
    {/if}
  </div>
{/if}

<style>
  /* Shrinks with the chat bar (the Browser pane can take most of the
     window): the label ends in an ellipsis rather than spilling out. */
  .wrap { position: relative; min-width: 46px; flex: 0 1 auto; }
  .chip { display: flex; align-items: center; gap: 5px; padding: 3px 9px; font-size: 12px; color: var(--text); background: var(--bg-1); border: 1px solid var(--border); border-radius: 8px; white-space: nowrap; max-width: 100%; min-width: 0; overflow: hidden; }
  .label { overflow: hidden; text-overflow: ellipsis; min-width: 0; }
  .chip:hover { background: var(--bg-2); border-color: var(--border-strong); }
  .pop {
    position: absolute; bottom: calc(100% + 8px); left: 0; z-index: 40; width: 280px; display: flex; flex-direction: column; gap: 6px;
    padding: var(--menu-pad); background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); box-shadow: var(--pop-shadow);
  }
  .list { display: flex; flex-direction: column; gap: 1px; }
  .opt { display: flex; justify-content: space-between; gap: 10px; text-align: left; padding: 5px 8px; font-size: 12.5px; border-radius: var(--menu-item-radius); }
  .opt.on { background: var(--accent-bg); color: var(--text); }
  .note { padding: 6px 8px; font-size: 12px; display: flex; gap: 6px; align-items: center; }
  .err { color: var(--danger); }
  .foot { display: flex; align-items: center; justify-content: space-between; gap: 10px; font-size: 11.5px; border-top: 1px solid var(--border); padding-top: 6px; }
  .foot button { padding: 3px 12px; flex: none; }
</style>
