// What the Browser pane gives a page to lay out in: a width, and the zoom
// that width is shown at. Kept apart from the pane's state so the maths can
// be tested on its own.

export type Width = "fit" | "desktop" | "laptop" | "tablet" | "phone";

/** The CSS pixels each width gives the page (fit: the room the pane has). */
export const WIDTHS: Record<Width, number> = { fit: 0, desktop: 1920, laptop: 1280, tablet: 768, phone: 390 };

/** The zoom factors the toolbar offers; 0 is "Fit", worked out by pageZoom. */
export const ZOOMS = [0, 0.33, 0.5, 0.67, 0.75, 0.9, 1, 1.25, 1.5, 2];

/** The zoom to show width at, in room CSS pixels of pane. A factor the user
 *  picked is used as it is; "Fit" (0) scales a picked width down until it
 *  fits, so Desktop 1920 can be read in a pane 520 px wide. Fit never zooms
 *  in, and leaves the "Fit" width (the pane's own room) alone. */
export function pageZoom(width: Width, zoom: number, room: number): number {
  if (zoom > 0) return zoom;
  const want = WIDTHS[width];
  if (!want || room <= 0 || room >= want) return 1;
  return Math.round((room / want) * 100) / 100;
}

/** How wide the view itself goes, of the room the pane has: a page zoomed
 *  out needs only factor × its width. */
export function viewWidth(width: Width, zoom: number, room: number): number {
  const want = WIDTHS[width];
  return want ? Math.min(want * pageZoom(width, zoom, room), room) : room;
}
