<script lang="ts">
  // What is attached to the next message, above the chat bar's text as
  // Claude Code shows it: images as tiles in a row of their own (a click
  // zooms in), then elements picked in the Browser and other files as pills
  // (a click on an element shows what goes with the message).
  import Icon from "../../core/ui/Icon.svelte";
  import type { Session } from "../../core/types";
  import ElementDetail from "./ElementDetail.svelte";
  import ImageZoom from "./ImageZoom.svelte";
  import { attachmentsFor, removeAttachment, type Attachment } from "./store.svelte";

  let { session }: { session: Session } = $props();
  const items = $derived(attachmentsFor(session.id));
  const tiles = $derived(items.filter((a) => a.thumb && a.kind !== "element"));
  const pills = $derived(items.filter((a) => !(a.thumb && a.kind !== "element")));

  let zoomed = $state<Attachment | null>(null);
  let detailId = $state<number | null>(null);
  const detail = $derived(pills.find((a) => a.id === detailId && a.element));
  let pillsEl = $state<HTMLDivElement>();

  const tip = (a: Attachment) => (a.error ? `${a.name}: ${a.error}` : (a.path ?? `${a.name} (uploading)`));

  function onwindowclick(e: MouseEvent) {
    if (detailId !== null && pillsEl && !pillsEl.contains(e.target as Node)) detailId = null;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && (detailId = null)} />

{#if tiles.length}
  <div class="tiles">
    {#each tiles as a (a.id)}
      <div class="tile" class:bad={a.state === "error"} title={tip(a)}>
        <button class="ghost shot" onclick={() => (zoomed = a)} aria-label="Zoom {a.name}">
          <img src={a.thumb} alt={a.name} />
        </button>
        {#if a.state === "uploading"}<span class="busy"><Icon name="loader" size={14} spin /></span>{/if}
        {#if a.state === "error"}<span class="busy err"><Icon name="alert" size={14} /></span>{/if}
        <button class="ghost x" title="Remove" onclick={() => removeAttachment(session.id, a.id)}><Icon name="x" size={11} /></button>
      </div>
    {/each}
  </div>
{/if}

{#if pills.length}
  <div class="pills" bind:this={pillsEl}>
    {#each pills as a (a.id)}
      <span class="pill" class:bad={a.state === "error"} class:on={detailId === a.id} title={a.kind === "element" ? (a.error ? tip(a) : "Show what goes with the message") : tip(a)}>
        <button class="ghost open" onclick={() => a.element && (detailId = detailId === a.id ? null : a.id)}>
          {#if a.state === "error"}<Icon name="alert" size={13} />
          {:else if a.state === "uploading"}<Icon name="loader" size={13} spin />
          {:else}<Icon name={a.kind === "element" ? "pointer" : "file"} size={13} />{/if}
          <span class="name" class:mono={a.kind === "element"}>{a.name}</span>
        </button>
        <button class="ghost x" title="Remove" onclick={() => removeAttachment(session.id, a.id)}><Icon name="x" size={11} /></button>
      </span>
    {/each}
    {#if detail?.element}
      <ElementDetail element={detail.element} picture={detail.thumb} />
    {/if}
  </div>
{/if}

{#if zoomed?.thumb}
  <ImageZoom src={zoomed.thumb} name={zoomed.name} onclose={() => (zoomed = null)} />
{/if}

<style>
  .tiles { display: flex; gap: 8px; overflow-x: auto; padding: 2px 2px 8px; }
  .tile { position: relative; flex: none; width: 116px; height: 84px; border-radius: 10px; border: 1px solid var(--border-strong); background: var(--bg-2); overflow: hidden; }
  .tile.bad { border-color: var(--danger); }
  .shot { display: block; width: 100%; height: 100%; padding: 0; border: 0; border-radius: 0; cursor: zoom-in; }
  .shot img { width: 100%; height: 100%; object-fit: cover; display: block; }
  .busy { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; background: rgba(0, 0, 0, 0.45); color: #fff; pointer-events: none; }
  .busy.err { color: var(--danger); }
  /* A fixed square, so it is a true circle whatever the icon's line box. */
  .tile .x {
    position: absolute; top: 5px; right: 5px; width: 20px; height: 20px; padding: 0; border: 0; border-radius: 50%;
    display: flex; align-items: center; justify-content: center; background: rgba(0, 0, 0, 0.7); color: #fff; opacity: 0;
  }
  .tile .x :global(svg) { vertical-align: 0; }
  .tile:hover .x, .tile .x:focus-visible { opacity: 1; }

  .pills { position: relative; display: flex; flex-wrap: wrap; gap: 6px; padding: 2px 2px 8px; }
  .pill { display: flex; align-items: center; max-width: 260px; height: 30px; padding: 0 4px 0 0; font-size: 12px; color: var(--text); background: var(--bg-2); border: 1px solid var(--border-strong); border-radius: 8px; }
  .pill.on { border-color: var(--accent); }
  .pill.bad { color: var(--danger); border-color: var(--danger); background: var(--danger-bg); }
  .open { display: flex; align-items: center; gap: 6px; min-width: 0; height: 100%; padding: 0 4px 0 9px; border: 0; color: inherit; background: none; }
  .name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .mono { font-family: var(--mono, monospace); font-size: 11.5px; }
  .pill .x { display: flex; padding: 3px; border-radius: 4px; color: var(--text-2); flex: none; }
  .pill .x:hover { color: var(--text); background: var(--bg-3); }
</style>
