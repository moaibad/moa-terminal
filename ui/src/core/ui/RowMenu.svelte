<script lang="ts">
  // A row's actions behind one ⋯ button, as a dropdown; the row's right
  // click opens the same menu at the pointer (call openAt). An item may hold
  // a submenu (New ▸). Fixed-position, so a scrolling sidebar never clips it.
  import { tick } from "svelte";
  import Icon from "./Icon.svelte";
  import ProviderLogo from "./ProviderLogo.svelte";
  import { fitMenu, placeSubmenu, type MenuItem } from "./menu";

  let { items, label = "More actions" }: { items: MenuItem[]; label?: string } = $props();

  let open = $state(false);
  let pos = $state({ x: 0, y: 0 });
  let sub = $state<{ index: number; x: number; y: number } | null>(null);
  let button = $state<HTMLButtonElement>();
  let menu = $state<HTMLDivElement>();
  let subMenu = $state<HTMLDivElement>();
  // Where left/top 0 lands on screen. Fixed means the window's corner,
  // unless an ancestor has a backdrop-filter, filter or transform: a glass
  // theme's dialog (History) has one, and the menu, counted from the
  // dialog's corner, opened far off to the bottom right of its ⋯.
  let origin = { x: 0, y: 0 };

  /** Opens the menu with its top-left corner at (x, y), kept on screen. */
  export async function openAt(x: number, y: number) {
    pos = { x, y };
    sub = null;
    open = true;
    await tick();
    if (menu) {
      const r = menu.getBoundingClientRect();
      origin = { x: r.left - pos.x, y: r.top - pos.y };
      const p = fitMenu(x, y, r.width, r.height, window.innerWidth, window.innerHeight);
      pos = { x: p.x - origin.x, y: p.y - origin.y };
      firstIn(menu)?.focus();
    }
  }

  function close() {
    open = false;
    sub = null;
  }

  function toggle(e: MouseEvent) {
    e.stopPropagation();
    if (open) {
      close();
      return;
    }
    const r = button!.getBoundingClientRect();
    void openAt(r.right - 180, r.bottom + 4);
  }

  async function openSub(index: number, el: HTMLElement, focus = false) {
    const r = el.getBoundingClientRect();
    sub = { index, x: r.right + 2 - origin.x, y: r.top - 4 - origin.y };
    await tick();
    if (!subMenu) return;
    const m = subMenu.getBoundingClientRect();
    const p = placeSubmenu(r, m.width, m.height, window.innerWidth, window.innerHeight);
    sub = { index, x: p.x - origin.x, y: p.y - origin.y };
    if (focus) firstIn(subMenu)?.focus();
  }

  function choose(it: MenuItem) {
    close();
    it.onselect?.();
  }

  function firstIn(el: HTMLElement | undefined) {
    return el?.querySelector<HTMLButtonElement>("button:not(:disabled)");
  }

  function inside(t: EventTarget | null) {
    const n = t as Node;
    return !!(menu?.contains(n) || subMenu?.contains(n) || button?.contains(n));
  }

  function onwindowpointer(e: PointerEvent) {
    if (open && !inside(e.target)) close();
  }

  function onkeydown(e: KeyboardEvent) {
    if (!open) return;
    const active = document.activeElement as HTMLElement | null;
    const inSub = !!(subMenu && active && subMenu.contains(active));
    if (e.key === "Escape") {
      e.preventDefault();
      if (inSub) {
        const parent = sub ? menu?.querySelector<HTMLButtonElement>(`button[data-index="${sub.index}"]`) : null;
        sub = null;
        parent?.focus();
      } else {
        close();
        button?.focus();
      }
    } else if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      const box = inSub ? subMenu : menu;
      const all = [...(box?.querySelectorAll<HTMLButtonElement>("button:not(:disabled)") ?? [])];
      const i = all.indexOf(active as HTMLButtonElement);
      all[(i + (e.key === "ArrowDown" ? 1 : -1) + all.length) % all.length]?.focus();
    } else if (e.key === "ArrowRight" && !inSub && active?.dataset.index) {
      const i = Number(active.dataset.index);
      if (items[i]?.children?.length) {
        e.preventDefault();
        void openSub(i, active, true);
      }
    } else if (e.key === "ArrowLeft" && inSub) {
      e.preventDefault();
      const parent = sub ? menu?.querySelector<HTMLButtonElement>(`button[data-index="${sub.index}"]`) : null;
      sub = null;
      parent?.focus();
    }
  }
</script>

<svelte:window onpointerdown={onwindowpointer} {onkeydown} onblur={close} onresize={close} />

{#if items.length}
  <button bind:this={button} class="ghost more" class:open title={label} aria-label={label} aria-haspopup="menu" aria-expanded={open} onclick={toggle}>
    <Icon name="more" size={14} />
  </button>
{/if}

{#snippet entry(it: MenuItem)}
  {#if it.logo}<ProviderLogo provider={it.logo} size={13} />{:else if it.icon}<Icon name={it.icon} size={13} />{:else}<span class="pad"></span>{/if}
  <span class="label">{it.label}</span>
{/snippet}

{#if open}
  <div bind:this={menu} class="menu moa-pop" role="menu" style="left:{pos.x}px; top:{pos.y}px">
    {#each items as it, i (i)}
      {#if it.separator}
        <div class="sep" role="separator"></div>
      {:else if it.children}
        <button
          class="ghost item"
          class:on={sub?.index === i}
          role="menuitem"
          aria-haspopup="menu"
          aria-expanded={sub?.index === i}
          data-index={i}
          disabled={it.disabled || !it.children.length}
          onpointerenter={(e) => void openSub(i, e.currentTarget)}
          onclick={(e) => void openSub(i, e.currentTarget, true)}
        >
          {@render entry(it)}<Icon name="chevron-right" size={12} />
        </button>
      {:else}
        <button class="ghost item" class:danger={it.danger} role="menuitem" data-index={i} disabled={it.disabled} onpointerenter={() => (sub = null)} onclick={() => choose(it)}>
          {@render entry(it)}
        </button>
      {/if}
    {/each}
  </div>
  {#if sub && items[sub.index]?.children}
    <div bind:this={subMenu} class="menu moa-pop" role="menu" style="left:{sub.x}px; top:{sub.y}px">
      {#each items[sub.index].children ?? [] as it, i (i)}
        {#if it.separator}
          <div class="sep" role="separator"></div>
        {:else}
          <button class="ghost item" class:danger={it.danger} role="menuitem" disabled={it.disabled} onclick={() => choose(it)}>
            {@render entry(it)}
          </button>
        {/if}
      {/each}
    </div>
  {/if}
{/if}

<style>
  .more { display: flex; padding: 3px; border: 0; color: var(--text-2); }
  .more:hover, .more.open { color: var(--text); background: transparent; }
  .menu {
    position: fixed; z-index: 60; min-width: 180px; max-width: 280px; padding: var(--menu-pad);
    display: flex; flex-direction: column; gap: 1px;
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); box-shadow: var(--pop-shadow);
  }
  .item { display: flex; align-items: center; gap: 8px; padding: 6px 8px; border: 0; border-radius: var(--menu-item-radius); text-align: left; color: var(--text); font-size: 13px; }
  .item:hover:not(:disabled), .item:focus-visible, .item.on { background: var(--bg-3); outline: none; }
  .item.danger { color: var(--danger); }
  .item:disabled { color: var(--text-3); }
  .label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .pad { width: 13px; flex: none; }
  .sep { height: 1px; background: var(--border); margin: 4px 2px; }
</style>
