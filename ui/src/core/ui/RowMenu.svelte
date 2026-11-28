<script lang="ts">
  // A row's actions behind one ⋯ button, as a dropdown; the row's right
  // click opens the same menu at the pointer (call openAt). Fixed-position,
  // so a scrolling sidebar never clips it.
  import { tick } from "svelte";
  import Icon from "./Icon.svelte";
  import ProviderLogo from "./ProviderLogo.svelte";
  import { fitMenu, type MenuItem } from "./menu";

  let { items, label = "More actions" }: { items: MenuItem[]; label?: string } = $props();

  let open = $state(false);
  let pos = $state({ x: 0, y: 0 });
  let button = $state<HTMLButtonElement>();
  let menu = $state<HTMLDivElement>();

  /** Opens the menu with its top-left corner at (x, y), kept on screen. */
  export async function openAt(x: number, y: number) {
    pos = { x, y };
    open = true;
    await tick();
    if (menu) {
      const r = menu.getBoundingClientRect();
      pos = fitMenu(x, y, r.width, r.height, window.innerWidth, window.innerHeight);
      menu.querySelector<HTMLButtonElement>("button:not(:disabled)")?.focus();
    }
  }

  function toggle(e: MouseEvent) {
    e.stopPropagation();
    if (open) {
      open = false;
      return;
    }
    const r = button!.getBoundingClientRect();
    void openAt(r.right - 180, r.bottom + 4);
  }

  function choose(it: MenuItem) {
    open = false;
    it.onselect?.();
  }

  function onwindowpointer(e: PointerEvent) {
    if (open && menu && !menu.contains(e.target as Node) && e.target !== button && !button?.contains(e.target as Node)) open = false;
  }

  function onkeydown(e: KeyboardEvent) {
    if (!open) return;
    if (e.key === "Escape") {
      open = false;
      button?.focus();
    } else if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      const all = [...(menu?.querySelectorAll<HTMLButtonElement>("button:not(:disabled)") ?? [])];
      const i = all.indexOf(document.activeElement as HTMLButtonElement);
      all[(i + (e.key === "ArrowDown" ? 1 : -1) + all.length) % all.length]?.focus();
    }
  }
</script>

<svelte:window onpointerdown={onwindowpointer} {onkeydown} onblur={() => (open = false)} onresize={() => (open = false)} />

{#if items.length}
  <button bind:this={button} class="ghost more" class:open title={label} aria-label={label} aria-haspopup="menu" aria-expanded={open} onclick={toggle}>
    <Icon name="more" size={14} />
  </button>
{/if}

{#if open}
  <div bind:this={menu} class="menu moa-pop" role="menu" style="left:{pos.x}px; top:{pos.y}px">
    {#each items as it, i (i)}
      {#if it.separator}
        <div class="sep" role="separator"></div>
      {:else}
        <button class="ghost item" class:danger={it.danger} role="menuitem" disabled={it.disabled} onclick={() => choose(it)}>
          {#if it.logo}<ProviderLogo provider={it.logo} size={13} />{:else if it.icon}<Icon name={it.icon} size={13} />{:else}<span class="pad"></span>{/if}
          <span class="label">{it.label}</span>
        </button>
      {/if}
    {/each}
  </div>
{/if}

<style>
  .more { display: flex; padding: 3px; border: 0; color: var(--text-2); }
  .more:hover, .more.open { color: var(--text); background: transparent; }
  .menu {
    position: fixed; z-index: 60; min-width: 180px; max-width: 280px; padding: 4px;
    display: flex; flex-direction: column; gap: 1px;
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--border-strong); border-radius: 10px; box-shadow: var(--pop-shadow);
  }
  .item { display: flex; align-items: center; gap: 8px; padding: 6px 8px; border: 0; border-radius: var(--radius); text-align: left; color: var(--text); font-size: 13px; }
  .item:hover:not(:disabled), .item:focus-visible { background: var(--bg-3); outline: none; }
  .item.danger { color: var(--danger); }
  .item:disabled { color: var(--text-3); }
  .label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .pad { width: 13px; flex: none; }
  .sep { height: 1px; background: var(--border); margin: 4px 2px; }
</style>
