<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import type { ToolBlock } from "../../core/types";
  import ChatImage from "./ChatImage.svelte";
  import CopyButton from "./CopyButton.svelte";
  import DiffView from "./DiffView.svelte";
  import Markdown from "./Markdown.svelte";
  import Todos from "./Todos.svelte";
  import { readableInput, splitTruncated } from "./toolinput";

  let { tool, sessionId = "", open: initiallyOpen = false }: { tool: ToolBlock; sessionId?: string; open?: boolean } = $props();
  let toggled = $state<boolean | null>(null);
  // An error shows why at once.
  const open = $derived(toggled ?? (initiallyOpen || tool.status === "error"));
  const output = $derived(splitTruncated(tool.output ?? ""));
  const input = $derived(tool.input ? readableInput(tool.input) : "");
  // A plan or a to-do list is the point of the tool: it shows without a click.
  const shown = $derived(!!tool.plan || !!tool.todos?.length);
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
  {#if shown}
    <div class="body">
      {#if tool.plan}<Markdown text={tool.plan} />{/if}
      {#if tool.todos?.length}<Todos todos={tool.todos} />{/if}
    </div>
  {/if}
  {#if open}
    <div class="detail">
      {#if tool.diff}
        <DiffView diff={tool.diff} />
      {:else if input && !shown}
        <pre class="mono">{input}</pre>
      {/if}
      {#if output.text || tool.images?.length}
        <div class="label faint">
          <span>Output</span>
          {#if output.text}<CopyButton text={() => output.text} />{/if}
        </div>
        {#if output.text}
          {#if tool.format === "markdown"}
            <div class="prose"><Markdown text={output.text} small /></div>
          {:else}
            <pre class="mono">{output.text}</pre>
          {/if}
        {/if}
        {#if output.truncated}<div class="cut faint">Truncated — full output in the Terminal</div>{/if}
        {#if tool.images?.length && sessionId}
          <div class="images">
            {#each tool.images as img (img.id)}<ChatImage {sessionId} image={img} />{/each}
          </div>
        {/if}
      {/if}
    </div>
  {/if}
</div>

<style>
  .tool { border: 1px solid var(--border); border-radius: var(--radius); margin: 4px 0; }
  .tool.err { border-color: var(--danger); }
  .head { width: 100%; display: flex; align-items: center; gap: 7px; border: 0; padding: 5px 8px; color: var(--text-2); text-align: left; }
  .title { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .body { border-top: 1px solid var(--border); padding: 4px 10px; }
  .body :global(.todos) { border: 0; padding: 2px 0; }
  .detail { border-top: 1px solid var(--border); padding: 6px 8px; }
  pre { margin: 0; white-space: pre-wrap; word-break: break-word; font-size: 12px; color: var(--text-2); max-height: 320px; overflow: auto; }
  .prose { max-height: 420px; overflow: auto; }
  .label { margin: 6px 0 2px; font-size: 11px; display: flex; align-items: center; justify-content: space-between; }
  .cut { font-size: 11px; margin-top: 3px; font-style: italic; }
  .images { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 6px; }
</style>
