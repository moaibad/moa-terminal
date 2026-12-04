// Where each frame sits on the board, and where the camera looking at it
// may go. Kept apart from the board's state so the maths can be tested on
// its own, the way the Browser pane's viewport maths is.
//
// Nothing here is stored: the board is laid out from the folder's own order
// every time, so a canvas is still a plain folder of HTML and a frame added
// by hand lands where its name says it should.

export interface Size {
  w: number;
  h: number;
}

/** What a frame needs for its box: the rest of it is the board's business. */
export interface FrameBox {
  name: string;
  title: string;
  w: number;
  h: number;
}

export interface Placed extends FrameBox {
  x: number;
  /** The top of the whole block, caption included: the frame itself is
   *  drawn CAPTION below it. One number for the block keeps the layout,
   *  the camera and the visibility test talking about the same box. */
  y: number;
  /** The row it landed in, so a caption can line up with its neighbours. */
  row: number;
}

export interface Laid {
  frames: Placed[];
  /** The whole board, captions and all, in board pixels. */
  size: Size;
}

/** Room a caption takes above its frame. */
export const CAPTION = 30;
/** Space between frames, and around the board. */
export const GAP = 44;
/** How wide the board is allowed to grow before it wraps to a new row.
 *  Wide enough for three ordinary frames, so the common case reads as a
 *  row of options rather than a column. */
export const BOARD_WIDTH = 1500;

/** lay places frames left to right in the order they came, wrapping when
 *  the row would pass `width`. A frame wider than the whole board gets a
 *  row to itself rather than being shrunk: the design is the thing being
 *  judged, and shrinking it would be judging something else. */
export function lay(frames: FrameBox[], width = BOARD_WIDTH): Laid {
  const placed: Placed[] = [];
  let x = 0;
  let y = 0;
  let rowHeight = 0;
  let row = 0;
  for (const f of frames) {
    const w = Math.max(1, f.w);
    const h = Math.max(1, f.h) + CAPTION;
    if (x > 0 && x + w > width) {
      y += rowHeight + GAP;
      x = 0;
      rowHeight = 0;
      row++;
    }
    placed.push({ ...f, w, h: h - CAPTION, x, y, row });
    x += w + GAP;
    rowHeight = Math.max(rowHeight, h);
  }
  const right = placed.reduce((m, p) => Math.max(m, p.x + p.w), 0);
  return { frames: placed, size: { w: right, h: y + rowHeight } };
}

export interface Camera {
  /** Board pixels, before the zoom, so a zoom change keeps the middle. */
  x: number;
  y: number;
  zoom: number;
}

export const MIN_ZOOM = 0.1;
export const MAX_ZOOM = 2;

export function clampZoom(zoom: number): number {
  if (!Number.isFinite(zoom) || zoom <= 0) return 1;
  return Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, zoom));
}

/** fit is the camera that shows the whole board at once, centred, never
 *  magnified past life size: a board of one small frame should not fill the
 *  window with a blown-up design. */
export function fit(board: Size, room: Size, pad = GAP): Camera {
  if (board.w <= 0 || board.h <= 0 || room.w <= 0 || room.h <= 0) {
    return { x: 0, y: 0, zoom: 1 };
  }
  const zoom = clampZoom(Math.min((room.w - pad * 2) / board.w, (room.h - pad * 2) / board.h, 1));
  return centre(board, room, zoom);
}

/** centre puts the board in the middle of the room at a given zoom. */
export function centre(board: Size, room: Size, zoom: number): Camera {
  const z = clampZoom(zoom);
  return { x: (room.w - board.w * z) / 2 / z, y: (room.h - board.h * z) / 2 / z, zoom: z };
}

/** keep holds a point of the board still while the zoom changes: the point
 *  under the pointer when someone zooms with the wheel. */
export function keep(cam: Camera, at: { x: number; y: number }, zoom: number): Camera {
  const z = clampZoom(zoom);
  // The board point under `at` must land under `at` again.
  const bx = at.x / cam.zoom - cam.x;
  const by = at.y / cam.zoom - cam.y;
  return { x: at.x / z - bx, y: at.y / z - by, zoom: z };
}

/** How much of the board must stay in the room: panning may push it to the
 *  edge but never off, so nobody loses their work off-screen. */
export const KEEP_VISIBLE = 80;

export function clamp(cam: Camera, board: Size, room: Size): Camera {
  const z = clampZoom(cam.zoom);
  const w = board.w * z;
  const h = board.h * z;
  if (w <= 0 || h <= 0) return { ...cam, zoom: z };
  const edge = Math.min(KEEP_VISIBLE, w, h);
  // In screen pixels: the board's left edge is cam.x * z.
  const minX = edge - w;
  const maxX = room.w - edge;
  const minY = edge - h;
  const maxY = room.h - edge;
  return {
    x: Math.min(maxX, Math.max(minX, cam.x * z)) / z,
    y: Math.min(maxY, Math.max(minY, cam.y * z)) / z,
    zoom: z,
  };
}

/** Which frames are close enough to the room to be worth a live iframe.
 *  Everything else is a placeholder: twenty live documents at once is how a
 *  board of designs turns into a slideshow. `margin` is screen pixels of
 *  slack, so a frame is loaded a little before it is scrolled to. */
export function visible(frames: Placed[], cam: Camera, room: Size, margin = 400): Set<string> {
  const z = clampZoom(cam.zoom);
  const out = new Set<string>();
  for (const f of frames) {
    const left = (f.x + cam.x) * z;
    const top = (f.y + cam.y) * z;
    const right = left + f.w * z;
    const bottom = top + (f.h + CAPTION) * z;
    if (right >= -margin && left <= room.w + margin && bottom >= -margin && top <= room.h + margin) {
      out.add(f.name);
    }
  }
  return out;
}
