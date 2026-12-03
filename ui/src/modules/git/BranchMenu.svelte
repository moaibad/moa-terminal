<script lang="ts">
  // The branch switcher: the branches this folder has, newest commit
  // first, with a box that filters them and offers to make the name typed
  // into a branch of its own.
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import { loadBranches, repoOf, switchTo } from "./store.svelte";

  let { sessionId, onclose }: { sessionId: string; onclose: () => void } = $props();

  const r = $derived(repoOf(sessionId));
  let find = $state("");
  const shown = $derived(r.branches.filter((b) => b.name.toLowerCase().includes(find.trim().toLowerCase())).slice(0, 60));
  const exists = $derived(r.branches.some((b) => b.name === find.trim()));

  $effect(() => {
    void loadBranches(sessionId);
  });

  async function go(name: string, create = false) {
    onclose();
    await switchTo(sessionId, name, create, create ? (r.state?.branch ?? "") : "");
  }
</script>

<div class="menu moa-pop" role="listbox" aria-label="Switch branch">
  <label class="find">
    <Icon name="search" size={13} />
    <!-- svelte-ignore a11y_autofocus -->
    <input bind:value={find} autofocus placeholder="Find or create a branch" aria-label="Find a branch" spellcheck="false" />
  </label>
  <div class="list">
    {#if !r.branches.length}<div class="faint row">Reading the branches… <Spinner size={12} /></div>{/if}
    {#each shown as b (b.name)}
      <button class="opt" role="option" aria-selected={!!b.current} onclick={() => void go(b.name)}>
        <span class="mark">{#if b.current}<Icon name="check" size={13} />{/if}</span>
        <span class="name" class:remote={b.remote}>{b.name}</span>
        <span class="head">{b.head ?? ""}</span>
      </button>
    {/each}
  </div>
  {#if find.trim() && !exists}
    <button class="opt new" onclick={() => void go(find.trim(), true)}>
      <span class="mark"><Icon name="plus" size={13} /></span>
      <span class="name">New branch <b>{find.trim()}</b> from {r.state?.branch ?? "here"}</span>
    </button>
  {/if}
</div>

<style>
  .menu {
    position: absolute; top: calc(100% + 4px); left: 0; right: 0; z-index: 45;
    display: flex; flex-direction: column; gap: 3px; padding: var(--menu-pad, 6px);
    border: 1px solid var(--pop-border); border-radius: var(--pop-radius);
  }
  .find { display: flex; align-items: center; gap: 6px; padding: 4px 8px; background: var(--input-bg); border: 1px solid var(--border); border-radius: 8px; color: var(--text-3); }
  .find input { flex: 1; min-width: 0; border: 0; outline: none; background: transparent; color: var(--text); padding: 0; font-size: 12.5px; }
  .list { max-height: 220px; overflow: auto; display: flex; flex-direction: column; gap: 2px; }
  .row { padding: 6px 8px; font-size: 12px; display: flex; gap: 6px; align-items: center; }
  .opt { display: flex; align-items: center; gap: 6px; padding: 5px 8px; border: 0; border-radius: var(--menu-item-radius, 7px); background: transparent; color: var(--text-2); text-align: left; font-size: 12.5px; }
  .opt:hover { background: var(--bg-3); color: var(--text); }
  .mark { width: 14px; flex: none; display: flex; color: var(--accent); }
  .name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-family: var(--mono, monospace); font-size: 12px; }
  .name.remote { color: var(--text-3); }
  .head { flex: none; max-width: 45%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 11px; color: var(--text-3); }
  .new .name { font-family: inherit; font-size: 12.5px; }
</style>
