<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import type { ToolBlock } from "../../core/types";

  let { tool, open: initiallyOpen = false }: { tool: ToolBlock; open?: boolean } = $props();
  let toggled = $state<boolean | null>(null);
  const open = $derived(toggled ?? initiallyOpen);
</script>

<div class="tool" class:err={tool.status === "error"}>
  <button class="head ghost" onclick={() => (toggled = !open)}>
    {#if tool.status === "running"}
      <Icon name="loader" size={13} spin />
    {:else if tool.status === "error"}
      <Icon name="alert" size={13} />
    {:else}
      <Icon name="check" size={13} />
    {/if}
    <span class="title">{tool.title || tool.name}</span>
    <Icon name={open ? "chevron-down" : "chevron-right"} size={13} />
  </button>
  {#if open}
    <div class="detail">
      {#if tool.diff}
        <div class="diff mono">
          {#if tool.diff.old}{#each tool.diff.old.split("\n") as l, i (i)}<div class="del">- {l}</div>{/each}{/if}
          {#each tool.diff.new.split("\n") as l, i (i)}<div class="add">+ {l}</div>{/each}
        </div>
      {:else if tool.input}
        <pre class="mono">{tool.input}</pre>
      {/if}
      {#if tool.output}
        <div class="label faint">Output</div>
        <pre class="mono">{tool.output}</pre>
      {/if}
    </div>
  {/if}
</div>

<style>
  .tool { border: 1px solid var(--border); border-radius: var(--radius); margin: 4px 0; }
  .tool.err { border-color: var(--danger); }
  .head { width: 100%; display: flex; align-items: center; gap: 7px; border: 0; padding: 5px 8px; color: var(--text-2); text-align: left; }
  .title { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .detail { border-top: 1px solid var(--border); padding: 6px 8px; }
  pre { margin: 0; white-space: pre-wrap; word-break: break-word; font-size: 12px; color: var(--text-2); max-height: 320px; overflow: auto; }
  .diff { font-size: 12px; max-height: 360px; overflow: auto; white-space: pre-wrap; word-break: break-word; }
  .del { color: var(--danger); }
  .add { color: var(--success); }
  .label { margin: 6px 0 2px; font-size: 11px; }
</style>
