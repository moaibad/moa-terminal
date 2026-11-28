import { rpc } from "../../core/rpc";
import type { UIState } from "../../core/types";

// Small UI memory kept by the daemon in ~/.moa/state/ui.json.
export const layout = $state({ sidebarCollapsed: false, lastProfileId: "", theme: "", loaded: false });

const loadedHooks: Array<() => void> = [];

/** Runs fn once the daemon's UI state has been read (or failed to). */
export function onLayoutLoaded(fn: () => void) {
  loadedHooks.push(fn);
  if (layout.loaded) fn();
}

/** Called by the profiles module once connected. */
export async function loadLayout() {
  try {
    const st = await rpc.call<UIState>("ui.get");
    layout.sidebarCollapsed = !!st?.sidebarCollapsed;
    layout.lastProfileId = st?.lastProfileId ?? "";
    layout.theme = st?.theme ?? "";
  } catch {
    // keep defaults
  } finally {
    layout.loaded = true;
    for (const fn of loadedHooks) fn();
  }
}

// ui.set replaces the whole file, so every field is always sent.
function save() {
  const st: UIState = { sidebarCollapsed: layout.sidebarCollapsed, lastProfileId: layout.lastProfileId, theme: layout.theme };
  void rpc.call("ui.set", st).catch(() => {});
}

export function toggleSidebar() {
  layout.sidebarCollapsed = !layout.sidebarCollapsed;
  save();
}

export function rememberTheme(id: string) {
  layout.theme = id;
  save();
}
