import { rpc } from "../../core/rpc";
import type { UIState } from "../../core/types";

// Small UI memory kept by the daemon in ~/.moa/state/ui.json.
export const layout = $state({ sidebarCollapsed: false, lastProfileId: "", loaded: false });

/** Called by the profiles module before it picks a profile. */
export async function loadLayout() {
  try {
    const st = await rpc.call<UIState>("ui.get");
    layout.sidebarCollapsed = !!st?.sidebarCollapsed;
    layout.lastProfileId = st?.lastProfileId ?? "";
  } catch {
    // keep defaults
  } finally {
    layout.loaded = true;
  }
}

function save() {
  void rpc.call("ui.set", { sidebarCollapsed: layout.sidebarCollapsed, lastProfileId: layout.lastProfileId }).catch(() => {});
}

export function toggleSidebar() {
  layout.sidebarCollapsed = !layout.sidebarCollapsed;
  save();
}

export function rememberProfile(id: string) {
  if (layout.lastProfileId === id) return;
  layout.lastProfileId = id;
  save();
}
