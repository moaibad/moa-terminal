<script lang="ts">
  import { renderMarkdown } from "./markdown";

  // Agent prose: replies, plans, a subagent's report, a compaction summary.
  let { text, small = false }: { text: string; small?: boolean } = $props();
</script>

<div class="md" class:small>{@html renderMarkdown(text)}</div>

<style>
  .md { line-height: 1.55; word-break: break-word; }
  .md.small { font-size: 12.5px; }
  .md :global(p) { margin: 4px 0 8px; }
  .md :global(a) { color: var(--accent); }
  .md :global(code), .md :global(.file-link) { font-family: var(--mono); font-size: 12px; background: var(--bg-2); padding: 1px 4px; border-radius: 4px; }
  .md :global(.task) { color: var(--text-3); margin-right: 2px; }
  .md :global(.task.done) { color: var(--success); }
  .md :global(li:has(> .task)), .md :global(li:has(> p > .task)) { list-style: none; margin-left: -1.1em; }
  .md :global(.md-img) { max-width: 100%; max-height: 360px; border-radius: 4px; }
  .md :global(.code) { border: 1px solid var(--border); border-radius: var(--radius); margin: 6px 0; overflow: hidden; }
  .md :global(.code-head) { display: flex; justify-content: space-between; align-items: center; padding: 2px 8px; background: var(--bg-2); color: var(--text-3); font-size: 11px; }
  .md :global(.code-head .copy) { padding: 1px 6px; font-size: 11px; color: var(--text-2); cursor: pointer; border-radius: 4px; user-select: none; }
  .md :global(.code-head .copy:hover) { color: var(--text); background: var(--bg-3); }
  .md :global(pre) { margin: 0; padding: 8px 10px; overflow: auto; background: var(--term-bg); }
  .md :global(pre code) { background: none; padding: 0; }
  .md :global(table) { border-collapse: collapse; margin: 6px 0; }
  .md :global(th), .md :global(td) { border: 1px solid var(--border); padding: 3px 8px; }
  .md :global(blockquote) { border-left: 3px solid var(--border-strong); margin: 4px 0; padding-left: 10px; color: var(--text-2); }
  .md :global(.hljs-keyword), .md :global(.hljs-built_in) { color: var(--hl-keyword); font-weight: 600; }
  .md :global(.hljs-string) { color: var(--hl-string); }
  .md :global(.hljs-number), .md :global(.hljs-literal) { color: var(--hl-number); }
  .md :global(.hljs-comment) { color: var(--hl-comment); font-style: italic; }
  .md :global(.hljs-title), .md :global(.hljs-function) { color: var(--hl-title); }
  .md :global(.hljs-attr), .md :global(.hljs-property) { color: var(--hl-attr); }
  .md :global(.hljs-addition) { color: var(--success); }
  .md :global(.hljs-deletion) { color: var(--danger); }
</style>
