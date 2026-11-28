// One entry of a row's ⋯ menu (RowMenu.svelte).
export interface MenuItem {
  label: string;
  icon?: string; // an Icon name
  logo?: string; // a provider id, drawn with ProviderLogo
  danger?: boolean;
  disabled?: boolean;
  separator?: boolean; // a divider line instead of an entry
  onselect?: () => void;
}

/** Where a fixed menu of size w×h opened at (x, y) fits inside the window:
 *  pushed left/up when it would cross the right/bottom edge. */
export function fitMenu(x: number, y: number, w: number, h: number, vw: number, vh: number, margin = 6): { x: number; y: number } {
  return {
    x: Math.max(margin, Math.min(x, vw - w - margin)),
    y: Math.max(margin, Math.min(y, vh - h - margin)),
  };
}
