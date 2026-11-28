<script lang="ts">
  import { terminals } from "./terminal";

  let { sessionId, visible }: { sessionId: string; visible: boolean } = $props();
  let host = $state<HTMLDivElement>();

  // Attach this session's xterm when shown; WebGL is released when hidden.
  $effect(() => {
    const id = sessionId;
    if (!visible || !host) {
      terminals.detach(id);
      return;
    }
    terminals.attach(id, host);
    const ro = new ResizeObserver(() => terminals.fit(id));
    ro.observe(host);
    return () => ro.disconnect();
  });
</script>

<div class="term" class:hidden={!visible} bind:this={host}></div>

<style>
  .term { flex: 1; min-height: 0; background: var(--term-bg); padding: 6px 0 0 8px; }
  .hidden { display: none; }
  .term :global(.xterm-host), .term :global(.xterm) { height: 100%; }
</style>
