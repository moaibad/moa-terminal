<script lang="ts">
  import BlockView from "./BlockView.svelte";
  import Line from "./Line.svelte";
  import { rowOpen, toggleRow } from "./store.svelte";
  import { runSummary, toolFigures, toolLook } from "./toolline";
  import type { ToolsSegment } from "./turns";

  // A run of calls as one line that sums them up — "Read 3 files, searched
  // twice" — opening to each of them.
  let { seg, sessionId = "", dir = "" }: { seg: ToolsSegment; sessionId?: string; dir?: string } = $props();

  const running = $derived(seg.tools.some((t) => t.status === "running"));
  const failed = $derived(seg.tools.filter((t) => t.status === "error").length);
  const look = $derived(toolLook(seg.tools[seg.tools.length - 1]));
  const figures = $derived(
    seg.tools.reduce(
      (acc, t) => {
        const f = toolFigures(t);
        return { add: acc.add + f.add, del: acc.del + f.del };
      },
      { add: 0, del: 0 },
    ),
  );
  const key = $derived(`tools:${seg.key}`);
  // A run still going shows itself; a finished one waits to be asked.
  const open = $derived(rowOpen(sessionId, key, running));
</script>

<Line
  icon={failed ? "alert" : look.icon}
  spin={running}
  label={runSummary(seg.tools)}
  tone={failed ? "danger" : running ? "now" : ""}
  name="Show the calls"
  opens
  chevron
  {open}
  onclick={() => toggleRow(sessionId, key, open)}
>
  {#snippet right()}
    {#if figures.add}<span class="add">+{figures.add}</span>{/if}
    {#if figures.del}<span class="del">−{figures.del}</span>{/if}
    {#if failed}<span class="del">{failed} failed</span>{/if}
  {/snippet}
</Line>

{#if open}
  <div class="items">
    {#each seg.items as s (s.key)}
      <BlockView block={s.block} {sessionId} {dir} thoughtKey={s.key} />
    {/each}
  </div>
{/if}

<style>
  .items { display: flex; flex-direction: column; padding-left: 21px; min-width: 0; }
  .add { color: var(--success); }
  .del { color: var(--danger); }
</style>
