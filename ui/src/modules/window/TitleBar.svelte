<script lang="ts">
  // The window's title bar (the window is frameless): the wordmark on the
  // left, minimise / maximise / close on the right, above both panels. Its
  // empty part moves the window; a double click maximises or restores it.
  import { titleBarPointerDown } from "./titlebar";
  import WindowControls from "./WindowControls.svelte";
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<header class="titlebar" onpointerdown={titleBarPointerDown}>
  <span class="word">moa</span>
  <span class="fill"></span>
  <WindowControls />
</header>

<style>
  .titlebar {
    flex: none; display: flex; align-items: center; height: 38px; padding-left: calc(var(--shell-pad) + 10px);
    background: var(--titlebar-bg); border-bottom: 1px solid var(--titlebar-border);
    --wails-draggable: drag; user-select: none;
  }
  .word { font-weight: 700; font-size: 14px; letter-spacing: -0.02em; margin-right: 8px; }
  .fill { flex: 1; align-self: stretch; }
</style>
