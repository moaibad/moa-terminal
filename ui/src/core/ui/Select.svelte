<script module lang="ts">
  export interface Option<V> { value: V; label: string; hint?: string }
</script>

<script lang="ts" generics="T extends string | number">
  // A dropdown drawn by moa instead of the system's: the native one ignores
  // the theme (a white-on-blue list on Windows). A button shows the current
  // option; its list opens below, with the keyboard (arrows, Enter, Esc) as
  // well as the mouse. The list's role lets the Browser pane's native view
  // step aside for it.
  import Icon from "./Icon.svelte";

  let {
    value,
    options,
    onchange,
    title = "",
    placeholder = "Choose…",
    align = "left",
  }: {
    value: T;
    options: Option<T>[];
    onchange: (v: T) => void;
    title?: string;
    placeholder?: string;
    align?: "left" | "right";
  } = $props();

  let open = $state(false);
  let at = $state(-1);
  let root = $state<HTMLDivElement>();

  const current = $derived(options.find((o) => o.value === value));

  function toggle() {
    open = !open;
    at = options.findIndex((o) => o.value === value);
  }

  function pick(o: Option<T>) {
    open = false;
    if (o.value !== value) onchange(o.value);
  }

  function onkeydown(e: KeyboardEvent) {
    if (!open) {
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        toggle();
      }
      return;
    }
    if (e.key === "Escape") {
      e.preventDefault();
      open = false;
    } else if (e.key === "ArrowDown") {
      e.preventDefault();
      at = Math.min(options.length - 1, at + 1);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      at = Math.max(0, at - 1);
    } else if (e.key === "Enter" && at >= 0) {
      e.preventDefault();
      pick(options[at]);
    }
  }

  function onwindowclick(e: MouseEvent) {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && open && (open = false)} />

<div class="select" bind:this={root}>
  <button class="trigger" class:open {title} aria-haspopup="listbox" aria-expanded={open} onclick={toggle} {onkeydown}>
    <span class="label">{current?.label ?? placeholder}</span>
    <Icon name="chevron-down" size={13} />
  </button>
  {#if open}
    <div class="list moa-pop" class:right={align === "right"} role="listbox">
      {#each options as o, i (o.value)}
        <button class="ghost opt" class:on={i === at} role="option" aria-selected={o.value === value} onmouseenter={() => (at = i)} onclick={() => pick(o)}>
          <span class="mark">{#if o.value === value}<Icon name="check" size={13} />{/if}</span>
          <span class="name">{o.label}</span>
          {#if o.hint}<span class="hint">{o.hint}</span>{/if}
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .select { position: relative; display: flex; }
  .trigger {
    display: flex; align-items: center; justify-content: space-between; gap: 8px; height: 32px; min-width: 86px; max-width: 200px;
    padding: 0 8px 0 11px; font-size: 13px; color: var(--text); background: var(--input-bg); border: 1px solid var(--border-strong); border-radius: 8px;
  }
  .trigger:hover, .trigger.open { border-color: var(--accent); background: var(--input-bg); }
  .label { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .list {
    position: absolute; top: calc(100% + 4px); left: 0; z-index: 45; min-width: 100%; max-height: 280px; overflow: auto;
    display: flex; flex-direction: column; gap: 2px; padding: var(--menu-pad); border: 1px solid var(--pop-border); border-radius: var(--pop-radius);
  }
  .list.right { left: auto; right: 0; }
  .opt { display: flex; align-items: center; gap: 6px; padding: 6px 12px 6px 8px; border: 0; border-radius: var(--menu-item-radius); text-align: left; font-size: 13px; color: var(--text); white-space: nowrap; }
  .opt.on { background: var(--bg-3); }
  .mark { width: 14px; flex: none; display: flex; color: var(--accent); }
  .name { flex: 1; }
  .hint { color: var(--text-3); font-size: 12px; }
</style>
