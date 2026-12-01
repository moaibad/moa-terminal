<script lang="ts">
  import type { ToolBlock } from "../../core/types";
  import ChatImage from "./ChatImage.svelte";
  import CopyButton from "./CopyButton.svelte";
  import DiffView from "./DiffView.svelte";
  import Line from "./Line.svelte";
  import Markdown from "./Markdown.svelte";
  import { rowOpen, toggleRow } from "./store.svelte";
  import Todos from "./Todos.svelte";
  import { readableInput, splitTruncated } from "./toolinput";
  import { doneVerb, nowVerb, toolDetail, toolFigures, toolLook } from "./toolline";

  // One call, as one line: what the agent did, to what, and what it changed.
  // It opens to the change or the output under its words.
  let { tool, sessionId = "", dir = "", open: openByDefault = false }: { tool: ToolBlock; sessionId?: string; dir?: string; open?: boolean } = $props();

  const running = $derived(tool.status === "running");
  const failed = $derived(tool.status === "error");
  const look = $derived(toolLook(tool));
  const detail = $derived(toolDetail(tool, dir));
  const figures = $derived(toolFigures(tool));
  const output = $derived(splitTruncated(tool.output ?? ""));
  const input = $derived(tool.input ? readableInput(tool.input) : "");
  // A plan or a to-do list is the point of the call: it shows without a click.
  const shown = $derived(!!tool.plan || !!tool.todos?.length);
  const key = $derived(`tool:${tool.id}`);
  // A failed call says why at once; so does the one the turn was told to open.
  const open = $derived(rowOpen(sessionId, key, openByDefault || failed));
  // A failure's reason belongs in its line, where the eye already is.
  const why = $derived(failed ? (output.text.split("\n").find((l) => l.trim()) ?? "").slice(0, 120) : "");
  const label = $derived(running ? nowVerb(look.verb) : failed ? "" : doneVerb(look.verb));
  const note = $derived(failed ? (why ? `failed: ${why}` : "failed") : (tool.note ?? ""));
</script>

<Line
  icon={failed ? "alert" : look.icon}
  spin={running}
  {label}
  detail={detail.text}
  dim={detail.dim}
  {note}
  noteTone={failed ? "danger" : ""}
  tone={failed ? "danger" : running ? "now" : ""}
  name={look.verb}
  opens
  {open}
  onclick={() => toggleRow(sessionId, key, open)}
>
  {#snippet right()}
    {#if figures.add}<span class="add">+{figures.add}</span>{/if}
    {#if figures.del}<span class="del">−{figures.del}</span>{/if}
  {/snippet}
</Line>

{#if shown}
  <div class="body">
    {#if tool.plan}<Markdown text={tool.plan} />{/if}
    {#if tool.todos?.length}<Todos todos={tool.todos} />{/if}
  </div>
{/if}

{#if open}
  <div class="body">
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
    {:else if !tool.diff && !input && !shown}
      <div class="faint cut">{running ? "Still running." : "No output."}</div>
    {/if}
  </div>
{/if}

<style>
  /* What a line opens to starts under its words, past its icon. */
  .body { padding: 2px 0 8px 21px; min-width: 0; }
  .body :global(.todos) { border: 0; padding: 2px 0; }
  pre { margin: 0; white-space: pre-wrap; word-break: break-word; font-size: 12px; color: var(--text-2); max-height: 320px; overflow: auto; }
  .prose { max-height: 420px; overflow: auto; }
  .label { margin: 6px 0 2px; font-size: 11px; display: flex; align-items: center; justify-content: space-between; }
  .cut { font-size: 11px; margin-top: 3px; font-style: italic; }
  .images { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 6px; }
  .add { color: var(--success); }
  .del { color: var(--danger); }
</style>
