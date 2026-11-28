// One entry of a row's ⋯ menu (RowMenu.svelte).
export interface MenuItem {
  label: string;
  icon?: string; // an Icon name
  logo?: string; // a provider id, drawn with ProviderLogo
  danger?: boolean;
  disabled?: boolean;
  separator?: boolean; // a divider line instead of an entry
  onselect?: () => void;
  children?: MenuItem[]; // a submenu (one level), opened on hover, click or →
}

/** Where a submenu of size w×h beside an item at rect r goes: to its right,
 *  else to its left when the right would cross the window's edge. */
export function placeSubmenu(r: { left: number; right: number; top: number }, w: number, h: number, vw: number, vh: number, margin = 6): { x: number; y: number } {
  const right = r.right + 2;
  const x = right + w + margin <= vw ? right : Math.max(margin, r.left - w - 2);
  return { x, y: Math.max(margin, Math.min(r.top - 4, vh - h - margin)) };
}

/** Where a fixed menu of size w×h opened at (x, y) fits inside the window:
 *  pushed left/up when it would cross the right/bottom edge. */
export function fitMenu(x: number, y: number, w: number, h: number, vw: number, vh: number, margin = 6): { x: number; y: number } {
  return {
    x: Math.max(margin, Math.min(x, vw - w - margin)),
    y: Math.max(margin, Math.min(y, vh - h - margin)),
  };
}
