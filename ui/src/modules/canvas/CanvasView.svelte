<script lang="ts">
  // The canvas in the work area: the gallery of canvases, or one of them as a
  // board. A fourth thing beside Chat, Terminal and an open file, shown the
  // same way — the panel is too narrow for a design and the work area is not.
  import Icon from "../../core/ui/Icon.svelte";
  import Select, { type Option } from "../../core/ui/Select.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import Board from "./Board.svelte";
  import { canvas, boardOf, boardFor, openCanvas, showPage, closeBoard, refreshList, reread, laidOut, setCam, fitBoard } from "./store.svelte";
  import { keep } from "./layout";

  let { sessionId, visible }: { sessionId: string; visible: boolean } = $props();

  const b = $derived(boardOf(sessionId));
  const pages = $derived(b.doc?.pages ?? []);
  const options = $derived<Option<number>[]>(pages.map((p, i) => ({ value: i, label: `${i + 1} · ${p.title}`, hint: `${p.frames.length} frame(s)` })));
  const zoom = $derived(Math.round(b.cam.zoom * 100));

  // The agent is what changes these files, and it prints while it does, so
  // the board reads the canvas again every couple of seconds while it shows.
  // Nothing watches the filesystem: a watcher would be a dependency and a
  // reconcile loop for a folder that is only ever a few files deep.
  $effect(() => {
    if (!visible) return;
    const id = sessionId;
    if (!boardOf(id).canvas) void refreshList();
    const t = setInterval(() => {
      if (boardOf(id).canvas) void reread(id);
      else void refreshList();
    }, 2000);
    return () => clearInterval(t);
  });

  function zoomBy(by: number) {
    const cam = boardFor(sessionId).cam;
    const size = laidOut(boardOf(sessionId)).size;
    // Without the board's own room here, the middle of the page is the
    // steady point: the toolbar's zoom is a coarse control, the wheel is the
    // precise one.
    setCam(sessionId, keep(cam, { x: 0, y: 0 }, cam.zoom * by), { w: size.w || 1, h: size.h || 1 });
  }

  const when = (ms: number) => {
    const mins = Math.max(0, Math.round((Date.now() - ms) / 60000));
    if (mins < 1) return "just now";
    if (mins < 60) return `${mins}m ago`;
    const hours = Math.round(mins / 60);
    if (hours < 24) return `${hours}h ago`;
    return `${Math.round(hours / 24)}d ago`;
  };
</script>

<div class="canvas" class:hidden={!visible}>
  {#if b.canvas}
    <div class="bar">
      <button class="ghost back" title="All canvases" onclick={() => closeBoard(sessionId)}>
        <Icon name="arrow-left" size={14} />
        {b.doc?.title ?? b.canvas}
      </button>
      {#if options.length > 1}
        <Select value={b.page} {options} onchange={(v) => showPage(sessionId, v)} title="Page" />
      {:else if options.length === 1}
        <span class="only muted">{options[0].label}</span>
      {/if}
      <div class="fill"></div>
      <button class="ghost" title="Zoom out" aria-label="Zoom out" onclick={() => zoomBy(1 / 1.25)}><Icon name="minus" size={14} /></button>
      <button class="ghost pct" title="Fit the whole page" onclick={() => fitBoard(sessionId, { w: 1, h: 1 })}>{zoom}%</button>
      <button class="ghost" title="Zoom in" aria-label="Zoom in" onclick={() => zoomBy(1.25)}><Icon name="plus" size={14} /></button>
    </div>
    {#if b.busy}
      <Spinner center label="Reading the canvas" />
    {:else if b.error}
      <p class="err">{b.error}</p>
    {:else}
      {#key `${b.canvas}/${b.page}`}<Board {sessionId} />{/key}
    {/if}
  {:else}
    <div class="gallery">
      <h2>Canvases</h2>
      {#if canvas.listError}
        <p class="err">{canvas.listError}</p>
      {:else if !canvas.listing}
        <Spinner label="Looking" />
      {:else if canvas.listing.canvases.length === 0}
        <p class="muted">
          No canvases yet. Ask the agent in this tab to design something, or make one with
          <code>moa_daemon canvas new TITLE</code>.
        </p>
      {:else}
        <ul>
          {#each canvas.listing.canvases as c (c.name)}
            <li>
              <button class="card" onclick={() => void openCanvas(sessionId, c.name)}>
                <span class="title">{c.title}</span>
                <span class="meta muted">
                  {c.pages} page{c.pages === 1 ? "" : "s"} · {c.frames} frame{c.frames === 1 ? "" : "s"} · {when(c.modified)}
                  {#if c.project}· {c.project}{/if}
                </span>
              </button>
            </li>
          {/each}
        </ul>
      {/if}
      {#if canvas.listing?.root}
        <p class="root faint mono">{canvas.listing.root}</p>
      {/if}
    </div>
  {/if}
</div>

<style>
  .canvas {
    flex: 1;
    min-height: 0;
    min-width: 0;
    display: flex;
    flex-direction: column;
    position: relative;
  }
  .hidden {
    display: none;
  }
  .bar {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    border-bottom: 1px solid var(--border);
  }
  .back {
    font-size: 14px;
    font-weight: 600;
    gap: 7px;
  }
  .only {
    font-size: 12.5px;
  }
  .fill {
    flex: 1;
  }
  .pct {
    min-width: 54px;
    font-variant-numeric: tabular-nums;
    font-size: 12.5px;
  }
  .err {
    padding: 10px 14px;
    font-size: 12.5px;
    color: var(--danger);
  }
  .gallery {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 26px 28px;
  }
  .gallery h2 {
    margin: 0 0 16px;
    font-size: 17px;
    font-weight: 600;
  }
  .gallery p {
    font-size: 13px;
    max-width: 62ch;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: 8px;
    grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  }
  .card {
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 3px;
    padding: 12px 14px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--bg-2);
    text-align: left;
  }
  .card:hover {
    border-color: var(--border-strong);
  }
  .title {
    font-size: 13.5px;
    color: var(--text);
  }
  .meta {
    font-size: 11.5px;
  }
  .root {
    margin-top: 22px;
    font-size: 11.5px;
  }
  code {
    font-family: var(--mono, monospace);
    font-size: 12px;
  }
</style>
