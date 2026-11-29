<script lang="ts">
  // Minimise / maximise / close for moa's frameless window, at the right end
  // of the tab bar (which is the title bar). Not shown in a plain browser,
  // and not on macOS: there the window keeps its own traffic lights on the
  // left, so a second set of buttons would be wrong (see TitleBar).
  import { isMac } from "../../core/platform";
  import { appWindow, inAppWindow } from "../../core/wails";

  const shown = inAppWindow() && !isMac;
  let maximised = $state(false);

  async function refresh() {
    maximised = await appWindow.isMaximised();
  }

  $effect(() => {
    if (!shown) return;
    void refresh();
    let t: ReturnType<typeof setTimeout> | undefined;
    const onresize = () => {
      clearTimeout(t);
      t = setTimeout(() => void refresh(), 80);
    };
    window.addEventListener("resize", onresize);
    return () => {
      clearTimeout(t);
      window.removeEventListener("resize", onresize);
    };
  });
</script>

{#if shown}
  <div class="controls">
    <button class="ghost ctl" title="Minimise" aria-label="Minimise" onclick={appWindow.minimise}>
      <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true"><path d="M0 5.5h10" /></svg>
    </button>
    <button class="ghost ctl" title={maximised ? "Restore" : "Maximise"} aria-label={maximised ? "Restore" : "Maximise"} onclick={appWindow.toggleMaximise}>
      {#if maximised}
        <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true"><path d="M2.5 2.5V.5h7v7h-2 M.5 2.5h7v7h-7z" /></svg>
      {:else}
        <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true"><path d="M.5 .5h9v9h-9z" /></svg>
      {/if}
    </button>
    <button class="ghost ctl close" title="Close window (sessions keep running)" aria-label="Close window" onclick={appWindow.close}>
      <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true"><path d="M.5 .5l9 9 M9.5 .5l-9 9" /></svg>
    </button>
  </div>
{/if}

<style>
  .controls { display: flex; align-self: stretch; flex: none; }
  .ctl { width: 46px; height: 100%; padding: 0; border: 0; border-radius: 0; display: flex; align-items: center; justify-content: center; color: var(--text-2); }
  .ctl:hover { background: var(--bg-3); color: var(--text); }
  .close:hover { background: var(--close-bg); color: var(--close-fg); }
  svg { fill: none; stroke: currentColor; stroke-width: 1; shape-rendering: geometricPrecision; }
</style>
