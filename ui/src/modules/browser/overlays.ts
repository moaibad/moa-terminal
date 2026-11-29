// A native web view draws above the whole page: a menu, dialog or popover
// of moa's that reaches into the Browser pane would be hidden under it.
// While one does, the pane's view is taken off screen.

export interface Box { left: number; top: number; right: number; bottom: number }

/** Whether any of the boxes overlaps the pane. */
export function covers(pane: Box, boxes: Box[]): boolean {
  return boxes.some((b) => b.left < pane.right && b.right > pane.left && b.top < pane.bottom && b.bottom > pane.top);
}

// What floats over moa's page: dialogs and their backdrop, menus, popovers.
const FLOATING = '[role="dialog"], [role="menu"], [role="listbox"], .moa-pop, .backdrop';

function floatingBoxes(): Box[] {
  const out: Box[] = [];
  for (const el of document.querySelectorAll<HTMLElement>(FLOATING)) {
    const r = el.getBoundingClientRect();
    if (r.width > 0 && r.height > 0) out.push(r);
  }
  return out;
}

/** Calls onChange(covered) whenever something floating starts or stops
 *  overlapping pane(). Returns a stop function. */
export function watchOverlays(pane: () => Box | null, onChange: (covered: boolean) => void): () => void {
  let last = false;
  let queued = 0;
  const check = () => {
    queued = 0;
    const p = pane();
    const now = !!p && covers(p, floatingBoxes());
    if (now !== last) {
      last = now;
      onChange(now);
    }
  };
  const schedule = () => {
    if (!queued) queued = requestAnimationFrame(check);
  };
  const mo = new MutationObserver(schedule);
  mo.observe(document.body, { childList: true, subtree: true, attributes: true, attributeFilter: ["class", "style", "open", "hidden"] });
  addEventListener("resize", schedule);
  schedule();
  return () => {
    mo.disconnect();
    removeEventListener("resize", schedule);
    if (queued) cancelAnimationFrame(queued);
  };
}
