<script lang="ts">
  // The surface the frames sit on: laid out from the folder's own order, and
  // looked at with a camera that pans and zooms freely. Nothing about the
  // camera reaches the canvas folder, so a board is still a plain folder.
  import { untrack } from "svelte";
  import Frame from "./Frame.svelte";
  import { boardOf, boardFor, laidOut, setCam, settleCam, frameAt } from "./store.svelte";
  import { centre, clampZoom, keep, visible, CAPTION, GAP, type Camera } from "./layout";

  let { sessionId }: { sessionId: string } = $props();

  const b = $derived(boardOf(sessionId));
  const laid = $derived(laidOut(b));
  const frames = $derived(b.doc?.pages[b.page]?.frames ?? []);

  let box = $state<HTMLDivElement>();
  let room = $state({ w: 0, h: 0 });
  const live = $derived(visible(laid.frames, b.cam, room));

  // The camera is settled once the room is measured: an unseen page is
  // fitted whole, one already looked at keeps where it was left.
  $effect(() => {
    void b.camFor;
    void room.w;
    void room.h;
    if (room.w > 0 && room.h > 0) settleCam(sessionId, untrack(() => room));
  });

  $effect(() => {
    if (!box) return;
    const measure = () => {
      const r = box!.getBoundingClientRect();
      room = { w: r.width, h: r.height };
    };
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(box);
    return () => ro.disconnect();
  });

  let dragging = $state(false);

  function down(e: PointerEvent) {
    if (e.button !== 0) return;
    dragging = true;
    box?.setPointerCapture(e.pointerId);
  }

  function move(e: PointerEvent) {
    if (!dragging) return;
    const cam = boardFor(sessionId).cam;
    setCam(sessionId, { ...cam, x: cam.x + e.movementX / cam.zoom, y: cam.y + e.movementY / cam.zoom }, room);
  }

  function up(e: PointerEvent) {
    dragging = false;
    if (box?.hasPointerCapture(e.pointerId)) box.releasePointerCapture(e.pointerId);
  }

  function wheel(e: WheelEvent) {
    e.preventDefault();
    const cam = boardFor(sessionId).cam;
    const r = box?.getBoundingClientRect();
    if (!r) return;
    if (e.ctrlKey || e.metaKey) {
      const at = { x: e.clientX - r.left, y: e.clientY - r.top };
      setCam(sessionId, keep(cam, at, cam.zoom * Math.exp(-e.deltaY / 400)), room);
      return;
    }
    setCam(sessionId, { ...cam, x: cam.x - e.deltaX / cam.zoom, y: cam.y - e.deltaY / cam.zoom }, room);
  }

  // The board is a surface someone looks around, so arrows move it and
  // +/-/0 work the zoom: the pointer is not the only way in.
  function keydown(e: KeyboardEvent) {
    const cam = boardFor(sessionId).cam;
    const step = e.shiftKey ? 240 : 80;
    const at = { x: room.w / 2, y: room.h / 2 };
    switch (e.key) {
      case "ArrowLeft":
        setCam(sessionId, { ...cam, x: cam.x + step / cam.zoom }, room);
        break;
      case "ArrowRight":
        setCam(sessionId, { ...cam, x: cam.x - step / cam.zoom }, room);
        break;
      case "ArrowUp":
        setCam(sessionId, { ...cam, y: cam.y + step / cam.zoom }, room);
        break;
      case "ArrowDown":
        setCam(sessionId, { ...cam, y: cam.y - step / cam.zoom }, room);
        break;
      case "+":
      case "=":
        setCam(sessionId, keep(cam, at, cam.zoom * 1.25), room);
        break;
      case "-":
        setCam(sessionId, keep(cam, at, cam.zoom / 1.25), room);
        break;
      case "0":
        setCam(sessionId, centre(laid.size, room, 1), room);
        break;
      default:
        return;
    }
    e.preventDefault();
  }

  /** Zoom to one frame, at life size where it fits. */
  function zoomTo(name: string) {
    const p = laid.frames.find((f) => f.name === name);
    if (!p || room.w <= 0) return;
    const block = { w: p.w, h: p.h + CAPTION };
    const z = clampZoom(Math.min((room.w - GAP * 2) / block.w, (room.h - GAP * 2) / block.h, 1));
    const cam: Camera = { zoom: z, x: (room.w - block.w * z) / 2 / z - p.x, y: (room.h - block.h * z) / 2 / z - p.y };
    setCam(sessionId, cam, room);
  }
</script>

<!-- A surface to look around rather than a control: role="application" is
     what it is, and the rules for a widget do not fit it. It takes focus and
     answers the arrows and +/-/0, which is the part that matters. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
  class="board"
  class:dragging
  bind:this={box}
  role="application"
  aria-label="Design board"
  tabindex="0"
  onpointerdown={down}
  onpointermove={move}
  onpointerup={up}
  onpointercancel={up}
  onwheel={wheel}
  onkeydown={keydown}
>
  <div class="layer" style="transform: translate({b.cam.x * b.cam.zoom}px, {b.cam.y * b.cam.zoom}px) scale({b.cam.zoom})">
    {#each laid.frames as p (p.name)}
      {@const f = frameAt(b, p.name)}
      {#if f}
        <Frame frame={f} x={p.x} y={p.y + CAPTION} live={live.has(p.name)} onzoom={() => zoomTo(p.name)} />
      {/if}
    {/each}
  </div>
  {#if frames.length === 0}
    <p class="empty faint">
      This page has no frames yet. The agent writes one HTML file per design option into the page's folder.
    </p>
  {/if}
</div>

<style>
  .board {
    position: relative;
    flex: 1;
    min-height: 0;
    overflow: hidden;
    cursor: grab;
    outline: none;
    background:
      radial-gradient(circle at 1px 1px, var(--border) 1px, transparent 0) 0 0 / 26px 26px,
      var(--work-bg, var(--bg));
  }
  .board.dragging {
    cursor: grabbing;
  }
  .layer {
    position: absolute;
    inset: 0;
    transform-origin: 0 0;
    will-change: transform;
  }
  .empty {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    text-align: center;
    padding: 0 40px;
    font-size: 13px;
    pointer-events: none;
  }
</style>
