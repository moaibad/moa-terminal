<script lang="ts">
  // One design option on the board: its name above it, the file itself in an
  // iframe below. The iframe takes no pointer events — the board is read
  // only, and a drag that started over a design must still pan the board.
  import Icon from "../../core/ui/Icon.svelte";
  import type { CanvasFrame } from "./api";
  import { CAPTION } from "./layout";

  let {
    frame,
    x,
    y,
    live,
    onzoom,
  }: {
    frame: CanvasFrame;
    x: number;
    y: number;
    /** Off-screen frames are an outline, not a document. */
    live: boolean;
    onzoom: () => void;
  } = $props();

  // The modified time is in the URL so a frame the agent just rewrote is
  // fetched again: an iframe cannot be reloaded from a parent of another
  // origin, but changing its src reloads it.
  //
  // No loading="lazy": the board already decides which frames are live from
  // where the camera is, and a second gate the browser owns can only leave a
  // frame blank that the board meant to show.
  const src = $derived(frame.url ? `${frame.url}?v=${frame.modified}` : "");
</script>

<div class="frame" style="left:{x}px; top:{y}px; width:{frame.w}px">
  <div class="cap" style="height:{CAPTION}px">
    <span class="name" title={frame.name}>{frame.title}</span>
    <button class="ghost zoom" title="Zoom to this frame" aria-label="Zoom to this frame" onclick={onzoom}>
      <Icon name="maximize" size={13} />
    </button>
  </div>
  {#if live && src}
    <iframe {src} title={frame.title} style="height:{frame.h}px" sandbox="allow-scripts"></iframe>
  {:else}
    <div class="holder" style="height:{frame.h}px">
      {#if !frame.url}<span class="faint">the canvas server is not running</span>{/if}
    </div>
  {/if}
</div>

<style>
  .frame {
    position: absolute;
  }
  .cap {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 0 2px;
  }
  .name {
    flex: 1;
    font-size: 14px;
    color: var(--text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .zoom {
    padding: 2px 5px;
    opacity: 0;
  }
  .frame:hover .zoom {
    opacity: 1;
  }
  iframe,
  .holder {
    display: block;
    width: 100%;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--bg-1);
    box-shadow: var(--panel-shadow, 0 14px 34px rgba(0, 0, 0, 0.35));
  }
  iframe {
    /* The board is read only: a click belongs to the board, not the design. */
    pointer-events: none;
    color-scheme: normal;
  }
  .holder {
    display: flex;
    align-items: center;
    justify-content: center;
    border-style: dashed;
    font-size: 12px;
  }
</style>
