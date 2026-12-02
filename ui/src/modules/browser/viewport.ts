// What the Browser pane gives a page to lay out in: the screen a visitor
// has, the zoom they set in their own browser, and the scale moa draws the
// result at to fit it in the pane. Kept apart from the pane's state so the
// maths can be tested on its own.

export type Screen = "fit" | "desktop" | "laptop" | "small" | "tablet" | "phone";

export interface Size { w: number; h: number }

/** The viewport each screen leaves a page at 100% browser zoom: the screen
 *  minus the browser's own chrome, the way DevTools quotes a viewport and
 *  not a monitor. The chrome taken off is Chrome or Safari maximized with
 *  no bookmarks bar, which costs another ~35 px — so these are a
 *  convention moa picks once, not a measurement of one machine. "fit" has
 *  no screen of its own: the pane's own room is it, unemulated. */
export const SCREENS: Record<Screen, Size> = {
  fit: { w: 0, h: 0 },
  desktop: { w: 1920, h: 937 }, // a 1920×1080 monitor
  laptop: { w: 1440, h: 789 }, // 1440×900, menu bar and all
  small: { w: 1366, h: 625 }, // 1366×768, still common on Windows
  tablet: { w: 768, h: 954 }, // iPad portrait, Safari
  phone: { w: 390, h: 664 }, // iPhone 14/15, Safari
};

/** The browser zooms the toolbar offers: what a visitor set with Ctrl/⌘ +.
 *  A visitor's zoom divides their viewport instead of magnifying the
 *  picture — at 150% a 1920 screen lays out as 1280 CSS pixels — which is
 *  the whole reason it is here. A site's tablet breakpoints fire on
 *  desktop monitors that way, and nothing else in moa could show it. */
export const ZOOMS = [0.5, 0.67, 0.8, 0.9, 1, 1.1, 1.25, 1.5, 1.75, 2];

/** What the pane shows, once a screen, a zoom and the pane's room are
 *  worked together. */
export interface Shown {
  /** The view's own size, in the pane's pixels. */
  view: Size;
  /** The window the page lays out for, in its own CSS pixels. */
  viewport: Size;
  /** The page zoom the view is given, so one CSS pixel of the page takes as
   *  many pane pixels as it would on the visitor's screen. */
  scale: number;
  /** How far the screen had to shrink to fit the pane (1: not at all). */
  fit: number;
}

/** The three numbers the view is placed with.
 *
 *  The order matters. The viewport comes first, because it is the one
 *  number a developer is here for: the screen divided by the visitor's
 *  zoom, in whole CSS pixels. The view is then that viewport drawn at the
 *  size it would take on the visitor's screen, shrunk by whatever it took
 *  to fit the pane — derived from the viewport rather than from the
 *  screen, so that the `view ÷ scale` the page works out for itself lands
 *  back on exactly the viewport asked for, and a breakpoint at 1536 is
 *  tested at 1536.
 *
 *  The screen is the physical thing, so the screen is what has to fit, and
 *  the visitor's zoom plays no part in that shrinking: a 1920 monitor at
 *  125% is 1536 CSS pixels whether moa can draw it life size or only at
 *  81%. */
export function shown(screen: Screen, zoom: number, room: Size): Shown {
  const s = SCREENS[screen];
  const want = s.w && s.h ? s : room;
  const z = zoom > 0 ? zoom : 1;
  const viewport = { w: Math.round(want.w / z), h: Math.round(want.h / z) };
  const fit = fitOf(viewport, z, room);
  const scale = z * fit;
  return { view: { w: viewport.w * scale, h: viewport.h * scale }, viewport, scale, fit };
}

/** How far a viewport shown at the visitor's zoom has to shrink to fit the
 *  room: never above 1, because a screen drawn larger than life tells no
 *  one anything, and rounded down to a hundredth, both so the view really
 *  does fit — one drawn a fraction wider than the pane covers moa's own UI
 *  — and so the toolbar has a round number to show. */
function fitOf(viewport: Size, zoom: number, room: Size): number {
  const w = viewport.w * zoom;
  const h = viewport.h * zoom;
  if (w <= 0 || h <= 0 || room.w <= 0 || room.h <= 0) return 1;
  return Math.max(0.01, Math.floor(Math.min(room.w / w, room.h / h, 1) * 100) / 100);
}
