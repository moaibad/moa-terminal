<script lang="ts">
  import type { Diff } from "../../core/types";
  import { diffCounts, diffRows } from "./diffrows";

  let { diff }: { diff: Diff } = $props();
  const rows = $derived(diffRows(diff));
  const counts = $derived(diffCounts(rows));
  const numbered = $derived(rows.some((r) => r.old !== undefined || r.new !== undefined));
</script>

<div class="diff mono">
  <div class="head faint">
    <span class="file">{diff.file}</span>
    <span class="add">+{counts.add}</span><span class="del">−{counts.del}</span>
  </div>
  <div class="rows">
    {#each rows as r, i (i)}
      {#if r.kind === "gap"}
        <div class="gap faint">⋯</div>
      {:else}
        <div class="row {r.kind}">
          {#if numbered}<span class="n">{r.old ?? ""}</span><span class="n">{r.new ?? ""}</span>{/if}
          <span class="sign">{r.kind === "add" ? "+" : r.kind === "del" ? "-" : " "}</span><span class="t">{r.text}</span>
        </div>
      {/if}
    {/each}
    {#if diff.truncated}<div class="gap faint">… more changes (full diff in the Terminal)</div>{/if}
  </div>
</div>

<style>
  .diff { font-size: 12px; }
  .head { display: flex; gap: 8px; font-size: 11px; margin-bottom: 3px; }
  .file { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .head .add { color: var(--success); }
  .head .del { color: var(--danger); }
  .rows { max-height: 360px; overflow: auto; background: var(--term-bg); border-radius: 4px; padding: 4px 0; }
  .row { display: flex; white-space: pre-wrap; word-break: break-word; padding-right: 8px; }
  .row.del { background: color-mix(in srgb, var(--danger) 14%, transparent); }
  .row.add { background: color-mix(in srgb, var(--success) 14%, transparent); }
  .row.del .t, .row.del .sign { color: var(--danger); }
  .row.add .t, .row.add .sign { color: var(--success); }
  .row.ctx .t { color: var(--text-2); }
  .n { flex: none; width: 3.5em; text-align: right; padding-right: 6px; color: var(--text-3); user-select: none; }
  .sign { flex: none; width: 1.4em; text-align: center; user-select: none; }
  .t { flex: 1; min-width: 0; }
  .gap { padding: 0 10px; user-select: none; }
</style>
