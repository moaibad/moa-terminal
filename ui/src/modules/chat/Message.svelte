<script lang="ts">
  import type { Message } from "../../core/types";
  import { renderMarkdown } from "./markdown";
  import ToolCall from "./ToolCall.svelte";

  let { message, openLastEdit = false }: { message: Message; openLastEdit?: boolean } = $props();
  let thinkingOpen = $state<Record<number, boolean>>({});

  const lastEditIndex = $derived.by(() => {
    if (!openLastEdit) return -1;
    for (let i = message.blocks.length - 1; i >= 0; i--) if (message.blocks[i].tool?.diff) return i;
    return -1;
  });
</script>

{#if message.role === "user"}
  <div class="user">{message.blocks.map((b) => b.text ?? "").join("\n")}</div>
{:else}
  <div class="assistant">
    {#each message.blocks as b, i (i)}
      {#if b.kind === "text" && b.text}
        <div class="md">{@html renderMarkdown(b.text)}</div>
      {:else if b.kind === "thinking"}
        <button class="thinking ghost" onclick={() => (thinkingOpen[i] = !thinkingOpen[i])}>
          {thinkingOpen[i] ? "▾" : "▸"} Thinking
        </button>
        {#if thinkingOpen[i]}<div class="thought">{b.text}</div>{/if}
      {:else if b.kind === "tool" && b.tool}
        <ToolCall tool={b.tool} open={i === lastEditIndex} />
      {/if}
    {/each}
  </div>
{/if}

<style>
  .user {
    align-self: flex-end; max-width: 78%; background: var(--bg-3); border-radius: 10px;
    padding: 7px 11px; white-space: pre-wrap; word-break: break-word;
  }
  .assistant { display: flex; flex-direction: column; max-width: 100%; }
  .thinking { align-self: flex-start; border: 0; color: var(--text-3); padding: 2px 0; font-size: 12px; }
  .thought { color: var(--text-3); white-space: pre-wrap; font-size: 12px; border-left: 2px solid var(--border); padding-left: 8px; margin: 2px 0 6px; }
  .md { line-height: 1.55; word-break: break-word; }
  .md :global(p) { margin: 4px 0 8px; }
  .md :global(a) { color: var(--accent); }
  .md :global(code) { font-family: var(--mono); font-size: 12px; background: var(--bg-2); padding: 1px 4px; border-radius: 4px; }
  .md :global(.code) { border: 1px solid var(--border); border-radius: var(--radius); margin: 6px 0; overflow: hidden; }
  .md :global(.code-head) { display: flex; justify-content: space-between; align-items: center; padding: 2px 8px; background: var(--bg-2); color: var(--text-3); font-size: 11px; }
  .md :global(.code-head .copy) { padding: 1px 6px; font-size: 11px; color: var(--text-2); cursor: pointer; border-radius: 4px; user-select: none; }
  .md :global(.code-head .copy:hover) { color: var(--text); background: var(--bg-3); }
  .md :global(pre) { margin: 0; padding: 8px 10px; overflow: auto; background: var(--term-bg); }
  .md :global(pre code) { background: none; padding: 0; }
  .md :global(table) { border-collapse: collapse; margin: 6px 0; }
  .md :global(th), .md :global(td) { border: 1px solid var(--border); padding: 3px 8px; }
  .md :global(blockquote) { border-left: 3px solid var(--border-strong); margin: 4px 0; padding-left: 10px; color: var(--text-2); }
  .md :global(.hljs-keyword), .md :global(.hljs-built_in) { color: #bb9af7; }
  .md :global(.hljs-string) { color: #9ece6a; }
  .md :global(.hljs-number), .md :global(.hljs-literal) { color: #ff9e64; }
  .md :global(.hljs-comment) { color: #565f89; }
  .md :global(.hljs-title), .md :global(.hljs-function) { color: #7aa2f7; }
  .md :global(.hljs-attr), .md :global(.hljs-property) { color: #7dcfff; }
  .md :global(.hljs-addition) { color: #9ece6a; }
  .md :global(.hljs-deletion) { color: #f7768e; }
</style>
