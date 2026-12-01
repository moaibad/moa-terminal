<script lang="ts">
  import type { Block } from "../../core/types";
  import ChatImage from "./ChatImage.svelte";
  import Line from "./Line.svelte";
  import Markdown from "./Markdown.svelte";
  import Notice from "./Notice.svelte";
  import { rowOpen, toggleRow } from "./store.svelte";
  import Todos from "./Todos.svelte";
  import ToolCall from "./ToolCall.svelte";

  // One block of an agent's turn.
  let { block, sessionId = "", dir = "", open = false, thoughtKey = "" }: { block: Block; sessionId?: string; dir?: string; open?: boolean; thoughtKey?: string } = $props();
  const key = $derived(`thought:${thoughtKey || (block.text ?? "").slice(0, 40)}`);
  const thinkingOpen = $derived(rowOpen(sessionId, key, false));
</script>

{#if block.kind === "text" && block.text}
  <Markdown text={block.text} />
{:else if block.kind === "thinking" && block.text}
  <Line icon="brain" label="Thought" name="Show the thought" opens open={thinkingOpen} onclick={() => toggleRow(sessionId, key, thinkingOpen)} />
  {#if thinkingOpen}<div class="thought">{block.text}</div>{/if}
{:else if block.kind === "notice"}
  <Notice {block} inline />
{:else if block.kind === "tool" && block.tool}
  <ToolCall tool={block.tool} {sessionId} {dir} {open} />
{:else if block.kind === "image" && block.image && sessionId}
  <div><ChatImage {sessionId} image={block.image} /></div>
{:else if block.kind === "todos" && block.todos?.length}
  <Todos todos={block.todos} />
{/if}

<style>
  .thought { color: var(--text-3); white-space: pre-wrap; font-size: 12px; border-left: 2px solid var(--border); padding-left: 8px; margin: 2px 0 6px 21px; }
</style>
