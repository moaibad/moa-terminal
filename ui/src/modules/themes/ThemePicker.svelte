<script lang="ts">
  // Sidebar footer button: the current theme, a click lists the others.
  import Icon from "../../core/ui/Icon.svelte";
  import { themes, themeById } from "./registry";
  import { pickTheme, theme } from "./store.svelte";

  let open = $state(false);
  let root = $state<HTMLDivElement>();
  const current = $derived(themeById(theme.id));

  function pick(id: string) {
    open = false;
    pickTheme(id);
  }

  function onwindowclick(e: MouseEvent) {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && (open = false)} />

<div class="wrap" bind:this={root}>
  <button class="ghost trigger" class:active={open} aria-expanded={open} aria-haspopup="menu" onclick={() => (open = !open)}>
    <Icon name="palette" size={14} /> Theme <span class="cur">{current?.name ?? ""}</span>
  </button>
  {#if open}
    <div class="menu moa-pop" role="menu">
      {#each themes as t (t.id)}
        <button class="ghost opt" class:on={t.id === theme.id} role="menuitemradio" aria-checked={t.id === theme.id} onclick={() => pick(t.id)}>
          <span class="swatch" style="background: linear-gradient(135deg, {t.swatch[0]} 50%, {t.swatch[1]} 50%)"></span>
          <span class="name">{t.name}</span>
          {#if t.id === theme.id}<Icon name="check" size={13} />{/if}
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .wrap { position: relative; }
  .trigger { display: flex; align-items: center; gap: 6px; width: 100%; text-align: left; color: var(--text-2); padding: 4px 6px; }
  .trigger.active { background: var(--bg-2); color: var(--text); }
  .cur { margin-left: auto; font-size: 11.5px; color: var(--text-3); }
  .menu {
    position: absolute; z-index: 30; left: 0; right: 0; bottom: calc(100% + 4px); display: flex; flex-direction: column; gap: 2px;
    padding: 4px; border: 1px solid var(--border-strong); border-radius: 10px;
  }
  .opt { display: flex; align-items: center; gap: 8px; padding: 6px 8px; text-align: left; }
  .opt.on { background: var(--accent-bg); }
  .swatch { width: 16px; height: 16px; border-radius: 5px; border: 1px solid var(--border-strong); flex: none; }
  .name { flex: 1; }
</style>
