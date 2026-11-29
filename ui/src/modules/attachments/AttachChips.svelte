<script lang="ts">
  // What is attached to the next message, above the chat bar's text as
  // Claude Code shows it: files and images as chips with a thumbnail, and
  // an element picked in the Browser as one chip.
  import Icon from "../../core/ui/Icon.svelte";
  import type { Session } from "../../core/types";
  import { attachmentsFor, removeAttachment } from "./store.svelte";

  let { session }: { session: Session } = $props();
  const items = $derived(attachmentsFor(session.id));
</script>

{#if items.length}
  <div class="chips">
    {#each items as a (a.id)}
      <span class="chip" class:bad={a.state === "error"} class:el={a.kind === "element"} title={a.error ? `${a.name}: ${a.error}` : a.kind === "element" ? `${a.name}: its selector, HTML, styles and picture go with the message` : (a.path ?? `${a.name} (uploading)`)}>
        {#if a.thumb}
          <img src={a.thumb} alt="" />
        {:else if a.state === "error"}
          <span class="ic"><Icon name="alert" size={14} /></span>
        {:else}
          <span class="ic"><Icon name={a.kind === "element" ? "crosshair" : "file"} size={14} /></span>
        {/if}
        <span class="name">{a.name}</span>
        {#if a.state === "uploading"}<Icon name="loader" size={12} spin />{/if}
        <button class="ghost x" title="Remove" onclick={() => removeAttachment(session.id, a.id)}><Icon name="x" size={11} /></button>
      </span>
    {/each}
  </div>
{/if}

<style>
  .chips { display: flex; flex-wrap: wrap; gap: 6px; padding: 2px 2px 8px; }
  .chip {
    display: flex; align-items: center; gap: 6px; max-width: 240px; height: 34px; padding: 0 4px 0 3px;
    font-size: 12px; color: var(--text); background: var(--bg-2); border: 1px solid var(--border-strong); border-radius: 8px;
  }
  .chip.bad { color: var(--danger); border-color: var(--danger); background: var(--danger-bg); }
  .chip img { width: 28px; height: 28px; object-fit: cover; border-radius: 5px; flex: none; }
  .ic { width: 28px; height: 28px; display: flex; align-items: center; justify-content: center; border-radius: 5px; background: var(--bg-3); color: var(--text-2); flex: none; }
  .el .name { font-family: var(--mono, monospace); font-size: 11.5px; }
  .name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .x { display: flex; padding: 3px; border-radius: 4px; color: var(--text-2); flex: none; }
  .x:hover { color: var(--text); background: var(--bg-3); }
</style>
