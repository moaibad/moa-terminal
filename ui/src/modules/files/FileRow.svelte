<script lang="ts">
  // One row of the Files tree: a folder that opens, or a file that opens
  // in the work area. The git letter sits at the end; on a folder it is
  // the roll-up of what is inside, so a change never hides in a shut one.
  // Its actions sit behind ⋯, and the row's right click opens the same
  // menu at the pointer — as the sidebar's rows do.
  import Icon from "../../core/ui/Icon.svelte";
  import RowMenu from "../../core/ui/RowMenu.svelte";
  import type { MenuItem } from "../../core/ui/menu";
  import type { Row } from "./store.svelte";

  let { row, selected, actions, onpick }: {
    row: Row;
    selected: boolean;
    actions: MenuItem[];
    onpick: (row: Row) => void;
  } = $props();

  let menu = $state<RowMenu>();

  // M and A are worth a colour; ? and the rest stay quiet.
  const tone = $derived(row.status === "A" ? "add" : row.status === "D" || row.status === "U" ? "gone" : row.status === "?" ? "new" : "mod");

  function oncontextmenu(e: MouseEvent) {
    e.preventDefault();
    void menu?.openAt(e.clientX, e.clientY);
  }
</script>

<!-- The right click only repeats what ⋯ offers, and the row's own
     control is the button inside it, which the keyboard reaches. -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="row" class:on={selected} class:ignored={row.ignored} style="padding-left: {4 + row.depth * 13}px" {oncontextmenu}>
  <button class="open" title={row.path} aria-expanded={row.dir ? row.open : undefined} onclick={() => onpick(row)}>
    {#if row.dir}
      <Icon name={row.open ? "chevron-down" : "chevron-right"} size={13} />
      <Icon name={row.open ? "folder-open" : "folder"} size={14} />
    {:else}
      <span class="gap"></span>
      <Icon name="file" size={14} />
    {/if}
    <span class="name">{row.name}</span>
  </button>
  {#if row.status}<span class="status {tone}">{row.status}</span>{/if}
  <span class="acts"><RowMenu bind:this={menu} items={actions} label={`${row.name}: actions`} /></span>
</div>

<style>
  .row { display: flex; align-items: center; border-radius: 7px; color: var(--text-2); }
  .row:hover { background: var(--bg-2); color: var(--text); }
  .row.on { background: var(--bg-3); color: var(--text); }
  .row.ignored { opacity: 0.5; }
  .open {
    flex: 1; min-width: 0; display: flex; align-items: center; gap: 6px; padding: 3px 2px 3px 2px;
    border: 0; background: transparent; color: inherit; text-align: left; font-size: 12.5px; line-height: 1.5;
  }
  .gap { width: 13px; flex: none; }
  .name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .status { flex: none; font-family: var(--mono, monospace); font-size: 10.5px; color: var(--text-3); padding: 0 2px; }
  .status.mod { color: var(--warning); }
  .status.add { color: var(--success); }
  .status.gone { color: var(--danger); }
  /* ⋯ shows on hover, and stays while its menu is open. */
  .acts { flex: none; opacity: 0; }
  .row:hover .acts, .acts:focus-within { opacity: 1; }
</style>
