<script lang="ts">
  import type { Snippet } from "svelte";

  let { title, onclose, children, actions, wide = false }: {
    title: string;
    onclose: () => void;
    children: Snippet;
    actions?: Snippet;
    wide?: boolean;
  } = $props();

  function onkeydown(e: KeyboardEvent) {
    if (e.key === "Escape") onclose();
  }
</script>

<svelte:window {onkeydown} />

<div class="backdrop" role="presentation" onclick={(e) => e.target === e.currentTarget && onclose()}>
  <div class="dialog" class:wide role="dialog" aria-modal="true" aria-label={title}>
    <div class="title">{title}</div>
    <div class="body">{@render children()}</div>
    {#if actions}<div class="actions">{@render actions()}</div>{/if}
  </div>
</div>

<style>
  .backdrop {
    position: fixed; inset: 0; background: var(--scrim);
    display: flex; align-items: center; justify-content: center; z-index: 50;
  }
  .dialog {
    width: min(420px, 92vw); max-height: 80vh; display: flex; flex-direction: column;
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); padding: 16px; box-shadow: var(--pop-shadow);
  }
  .dialog.wide { width: min(640px, 94vw); }
  .title { font-weight: 600; font-size: 14px; margin-bottom: 8px; }
  .body { overflow: auto; color: var(--text-2); }
  .actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 14px; }
</style>
