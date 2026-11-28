<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import type { Block } from "../../core/types";
  import Markdown from "./Markdown.svelte";

  // A line about the conversation rather than in it: compaction, an
  // interruption, an error, a hidden thought.
  let { block, inline = false }: { block: Block; inline?: boolean } = $props();
  let open = $state(false);
</script>

<div class="notice {block.level ?? 'info'}" class:inline>
  {#if block.level === "error"}<Icon name="alert" size={12} />{/if}
  <span class="text">{block.text}</span>
  {#if block.detail}
    <button class="ghost more" onclick={() => (open = !open)}>{open ? "Hide" : "Show"} summary</button>
  {/if}
</div>
{#if open && block.detail}
  <div class="detail"><Markdown text={block.detail} small /></div>
{/if}

<style>
  .notice { display: flex; align-items: center; justify-content: center; gap: 8px; font-size: 12px; color: var(--text-3); }
  .notice:not(.inline)::before, .notice:not(.inline)::after { content: ""; flex: 1; border-top: 1px solid var(--border); }
  .notice.inline { justify-content: flex-start; padding: 2px 0; }
  .notice.faint .text { font-style: italic; }
  .notice.error { color: var(--danger); }
  .notice.inline.error { border: 1px solid var(--danger); background: var(--danger-bg); border-radius: var(--radius); padding: 5px 8px; margin: 4px 0; }
  .more { font-size: 11px; padding: 1px 6px; color: var(--text-2); }
  .detail { font-size: 12px; color: var(--text-2); border-left: 2px solid var(--border); padding-left: 10px; margin: 4px 0 2px; max-height: 360px; overflow: auto; }
</style>
