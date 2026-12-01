<script lang="ts">
  // The step chips over a form's question. Both cards show them, so a form
  // looks the same whether moa holds the answers (FormCard) or reads the
  // steps off the agent's screen (AskCard) — only where they can lead
  // differs, which the card says with `canGo`.
  import Icon from "../../core/ui/Icon.svelte";

  let {
    labels,
    at,
    done,
    busy = false,
    canGo = () => false,
    ongo,
  }: {
    labels: string[];
    at: number; // 1-based
    done: boolean[];
    busy?: boolean;
    canGo?: (i: number) => boolean;
    ongo?: (i: number) => void;
  } = $props();
</script>

<div class="steps" role="tablist">
  {#each labels as l, i (i)}
    {@const now = i === at - 1}
    <button
      class="step"
      class:on={now}
      class:done={done[i]}
      role="tab"
      aria-selected={now}
      disabled={busy || now || !canGo(i)}
      onclick={() => ongo?.(i)}
    >
      {#if done[i]}<Icon name="check" size={11} />{/if}{l}
    </button>
  {/each}
  <span class="faint count">{at} of {labels.length}</span>
</div>

<style>
  .steps { display: flex; flex-wrap: wrap; gap: 4px; align-items: center; padding: 0 6px 2px; }
  .step { display: inline-flex; align-items: center; gap: 4px; font-size: 12px; padding: 2px 10px; border-radius: 999px; border: 1px solid var(--border); background: transparent; color: var(--text-3); transition: background 0.12s, color 0.12s, border-color 0.12s; }
  .step:hover:not(:disabled) { background: var(--bg-3); color: var(--text); }
  .step:disabled { cursor: default; }
  .step.done { color: var(--text-2); }
  .step.on { background: var(--accent-bg); border-color: var(--border-strong); color: var(--text); }
  .count { font-size: 12px; }
</style>
