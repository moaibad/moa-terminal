import { test } from "node:test";
import assert from "node:assert/strict";
import { lay, fit, keep, clamp, centre, visible, CAPTION, GAP, BOARD_WIDTH, MIN_ZOOM, MAX_ZOOM, type FrameBox } from "../src/modules/canvas/layout.ts";

const frame = (name: string, w = 420, h = 330): FrameBox => ({ name, title: name, w, h });

test("frames flow left to right in the order the folder gave them", () => {
  const l = lay([frame("a"), frame("b"), frame("c")], 1500);
  assert.deepEqual(
    l.frames.map((f) => [f.name, f.x, f.y, f.row]),
    [
      ["a", 0, 0, 0],
      ["b", 420 + GAP, 0, 0],
      ["c", (420 + GAP) * 2, 0, 0],
    ],
  );
  // The board is as wide as its widest row and as tall as the blocks in it.
  assert.equal(l.size.w, 420 * 3 + GAP * 2);
  assert.equal(l.size.h, 330 + CAPTION);
});

test("a row wraps rather than running off the side", () => {
  // Four 420-wide frames do not fit in 1500 with gaps, so the fourth wraps.
  const l = lay([frame("a"), frame("b"), frame("c"), frame("d")], 1500);
  assert.equal(l.frames[3].row, 1);
  assert.equal(l.frames[3].x, 0);
  assert.equal(l.frames[3].y, 330 + CAPTION + GAP);
  assert.equal(l.size.h, (330 + CAPTION) * 2 + GAP);
});

test("a row is as tall as its tallest frame, and the next row clears it", () => {
  const l = lay([frame("short", 420, 200), frame("tall", 420, 600), frame("c"), frame("next")], 1000);
  assert.equal(l.frames[0].row, 0);
  assert.equal(l.frames[1].row, 0);
  assert.equal(l.frames[2].row, 1); // 3 × 420 + gaps is past 1000
  assert.equal(l.frames[2].y, 600 + CAPTION + GAP);
});

test("a frame wider than the board gets its own row and keeps its size", () => {
  // Shrinking it would mean judging a design at a size nobody asked for.
  const l = lay([frame("a"), frame("wide", 2000, 800), frame("b")], 1500);
  assert.equal(l.frames[1].row, 1);
  assert.equal(l.frames[1].w, 2000);
  assert.equal(l.frames[2].row, 2);
  assert.equal(l.size.w, 2000);
});

test("an empty page lays out to nothing rather than to NaN", () => {
  const l = lay([], 1500);
  assert.deepEqual(l.frames, []);
  assert.deepEqual(l.size, { w: 0, h: 0 });
  // And the camera over it is still usable.
  assert.deepEqual(fit(l.size, { w: 800, h: 600 }), { x: 0, y: 0, zoom: 1 });
});

test("fit shows the whole board and never magnifies it", () => {
  const board = { w: 3000, h: 1000 };
  const room = { w: 1200, h: 800 };
  const c = fit(board, room);
  assert.ok(c.zoom < 1);
  // Everything is inside the room, with the padding asked for.
  assert.ok(board.w * c.zoom <= room.w);
  assert.ok(board.h * c.zoom <= room.h);
  // A board smaller than the room is centred at life size, not blown up.
  const small = fit({ w: 400, h: 300 }, room);
  assert.equal(small.zoom, 1);
  assert.equal(small.x * small.zoom, (room.w - 400) / 2);
  assert.equal(small.y * small.zoom, (room.h - 300) / 2);
});

test("zooming holds the point under the pointer still", () => {
  const cam = centre({ w: 1000, h: 800 }, { w: 1200, h: 800 }, 1);
  const at = { x: 300, y: 200 };
  const boardPoint = { x: at.x / cam.zoom - cam.x, y: at.y / cam.zoom - cam.y };
  for (const z of [0.25, 0.5, 1.4, 2]) {
    const next = keep(cam, at, z);
    assert.ok(Math.abs((boardPoint.x + next.x) * next.zoom - at.x) < 1e-9, `x at ${z}`);
    assert.ok(Math.abs((boardPoint.y + next.y) * next.zoom - at.y) < 1e-9, `y at ${z}`);
  }
});

test("the zoom stays between the limits however it is asked for", () => {
  assert.equal(keep({ x: 0, y: 0, zoom: 1 }, { x: 0, y: 0 }, 99).zoom, MAX_ZOOM);
  assert.equal(keep({ x: 0, y: 0, zoom: 1 }, { x: 0, y: 0 }, 0.001).zoom, MIN_ZOOM);
  assert.equal(clamp({ x: 0, y: 0, zoom: 0 }, { w: 100, h: 100 }, { w: 10, h: 10 }).zoom, 1);
  assert.equal(clamp({ x: 0, y: 0, zoom: NaN }, { w: 100, h: 100 }, { w: 10, h: 10 }).zoom, 1);
});

test("panning cannot push the board off the screen", () => {
  const board = { w: 2000, h: 1500 };
  const room = { w: 1000, h: 700 };
  // Dragged far to the left and up: some of it must still be in the room.
  const far = clamp({ x: -99999, y: -99999, zoom: 1 }, board, room);
  assert.ok(far.x * far.zoom + board.w >= 0, "the board left the room on the left");
  assert.ok(far.y * far.zoom + board.h >= 0, "the board left the room above");
  const other = clamp({ x: 99999, y: 99999, zoom: 1 }, board, room);
  assert.ok(other.x * other.zoom <= room.w, "the board left the room on the right");
  assert.ok(other.y * other.zoom <= room.h, "the board left the room below");
  // A camera already in view is not moved.
  const inside = { x: -100, y: -50, zoom: 1 };
  assert.deepEqual(clamp(inside, board, room), inside);
});

test("only the frames near the room are live; the rest are placeholders", () => {
  // Twenty live documents at once is how a board turns into a slideshow.
  const l = lay(Array.from({ length: 30 }, (_, i) => frame(`f${i}`)), BOARD_WIDTH);
  const room = { w: 1200, h: 800 };
  const top = fit(l.size, room);
  const near = visible(l.frames, { x: 0, y: 0, zoom: 1 }, room, 0);
  assert.ok(near.size > 0 && near.size < l.frames.length, `near = ${near.size}`);
  assert.ok(near.has("f0"));
  assert.ok(!near.has("f29"));
  // Zoomed out to the whole board, everything is in view.
  assert.equal(visible(l.frames, top, room, 0).size, l.frames.length);
});

test("a frame scrolled just past the edge is loaded before it is reached", () => {
  const l = lay([frame("a"), frame("b")], 1500);
  const room = { w: 430, h: 800 };
  // b starts past the right edge of a 430-wide room.
  assert.ok(!visible(l.frames, { x: 0, y: 0, zoom: 1 }, room, 0).has("b"));
  assert.ok(visible(l.frames, { x: 0, y: 0, zoom: 1 }, room, 400).has("b"));
});
