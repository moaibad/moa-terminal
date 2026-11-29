// A native web view draws above the whole page: a menu, dialog or popover
// of moa's that reaches into the Browser pane would be hidden under it.
// Where the platform can, the view gets holes cut where they reach over it
// (the page stays live and on screen); elsewhere it is taken off screen
// while one does.

export interface Box { left: number; top: number; right: number; bottom: number }

/** A part of the pane's view, from its top left corner (CSS pixels). */
export interface Hole { x: number; y: number; width: number; height: number; radius: number }

/** Whether any of the boxes overlaps the pane. */
export function covers(pane: Box, boxes: Box[]): boolean {
  return boxes.some((b) => b.left < pane.right && b.right > pane.left && b.top < pane.bottom && b.bottom > pane.top);
}

/** The floating boxes that overlap the pane, as holes in its view. */
export function holesOver(pane: Box, items: { box: Box; radius: number }[]): Hole[] {
  return items
    .filter((i) => covers(pane, [i.box]))
    .map(({ box, radius }) => ({ x: box.left - pane.left, y: box.top - pane.top, width: box.right - box.left, height: box.bottom - box.top, radius }));
}

// What floats over moa's page: dialogs and their backdrop, menus, popovers.
const FLOATING = '[role="dialog"], [role="menu"], [role="listbox"], .moa-pop, .backdrop';

function floating(): { box: Box; radius: number }[] {
  const out: { box: Box; radius: number }[] = [];
  for (const el of document.querySelectorAll<HTMLElement>(FLOATING)) {
    const r = el.getBoundingClientRect();
    if (r.width > 0 && r.height > 0) out.push({ box: r, radius: parseFloat(getComputedStyle(el).borderTopLeftRadius) || 0 });
  }
  return out;
}

/** Calls onChange(holes) whenever what floats over pane() changes: moves,
 *  grows, opens or closes. Returns a stop function. */
export function watchOverlays(pane: () => Box | null, onChange: (holes: Hole[]) => void): () => void {
  let last = "[]";
  let queued = 0;
  const check = () => {
    queued = 0;
    const p = pane();
    const now = p ? holesOver(p, floating()) : [];
    const key = JSON.stringify(now);
    if (key !== last) {
      last = key;
      onChange(now);
    }
  };
  const schedule = () => {
    if (!queued) queued = requestAnimationFrame(check);
  };
  const mo = new MutationObserver(schedule);
  mo.observe(document.body, { childList: true, subtree: true, attributes: true, attributeFilter: ["class", "style", "open", "hidden"] });
  addEventListener("resize", schedule);
  // A menu that scrolls with its page (or a page that scrolls under one)
  // moves without a mutation.
  addEventListener("scroll", schedule, true);
  schedule();
  return () => {
    mo.disconnect();
    removeEventListener("resize", schedule);
    removeEventListener("scroll", schedule, true);
    if (queued) cancelAnimationFrame(queued);
  };
}
