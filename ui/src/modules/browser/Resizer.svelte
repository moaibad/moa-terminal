<script lang="ts">
  // The handle between a session's chat or terminal and its Browser pane.
  // Pointer capture keeps the drag going over the native page.
  import { browser, setPanelWidth } from "./store.svelte";

  let startX = 0;
  let startW = 0;

  function down(e: PointerEvent) {
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    startX = e.clientX;
    startW = browser.panelWidth;
  }

  function move(e: PointerEvent) {
    if (!(e.currentTarget as HTMLElement).hasPointerCapture(e.pointerId)) return;
    const max = Math.max(320, window.innerWidth * 0.75);
    setPanelWidth(Math.min(max, Math.max(280, startW + (startX - e.clientX))));
  }
</script>

<div class="handle" role="separator" aria-orientation="vertical" aria-label="Resize the Browser" onpointerdown={down} onpointermove={move}></div>

<style>
  .handle { flex: none; width: 5px; margin-right: -3px; cursor: col-resize; z-index: 2; }
  .handle:hover { background: var(--border-strong); }
</style>
