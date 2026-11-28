<script lang="ts">
  import type { Message } from "../../core/types";
  import ChatImage from "./ChatImage.svelte";
  import Notice from "./Notice.svelte";
  import Turn from "./Turn.svelte";
  import { when } from "./when";

  let { message, sessionId = "", openLastEdit = false }: { message: Message; sessionId?: string; openLastEdit?: boolean } = $props();
  const text = $derived(
    message.blocks
      .filter((b) => b.kind === "text")
      .map((b) => b.text ?? "")
      .join("\n"),
  );
  const shells = $derived(message.blocks.filter((b) => b.kind === "shell"));
  const images = $derived(message.blocks.filter((b) => b.kind === "image" && b.image));
</script>

{#if message.role === "user"}
  <div class="user" title={when(message.time)}>
    {#if text}<div class="text">{text}</div>{/if}
    {#each shells as b, i (i)}
      <div class="shell mono">
        {#if b.text}<div class="cmd"><span class="faint">$</span> {b.text}</div>{/if}
        {#if b.detail}<pre>{b.detail}</pre>{/if}
      </div>
    {/each}
    {#if images.length && sessionId}
      <div class="images">
        {#each images as b (b.image!.id)}<ChatImage {sessionId} image={b.image!} />{/each}
      </div>
    {/if}
  </div>
{:else if message.role === "system"}
  <div title={when(message.time)}>
    {#each message.blocks as b, i (i)}
      {#if b.kind === "notice"}<Notice block={b} />{/if}
    {/each}
  </div>
{:else}
  <Turn messages={[message]} {sessionId} {openLastEdit} />
{/if}

<style>
  .user {
    align-self: flex-end; max-width: 78%; background: var(--bg-3); border-radius: 10px;
    padding: 7px 11px; display: flex; flex-direction: column; gap: 6px; min-width: 0;
  }
  .text { white-space: pre-wrap; word-break: break-word; }
  .shell { font-size: 12px; }
  .cmd { white-space: pre-wrap; word-break: break-word; }
  .shell pre { margin: 4px 0 0; padding: 6px 8px; background: var(--term-bg); border-radius: 4px; white-space: pre-wrap; word-break: break-word; max-height: 240px; overflow: auto; color: var(--text-2); }
  .images { display: flex; flex-wrap: wrap; gap: 6px; }
</style>
