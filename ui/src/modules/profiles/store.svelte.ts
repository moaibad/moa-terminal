import { rpc } from "../../core/rpc";
import type { ConfigSnapshot, Profile, Project } from "../../core/types";
import { onConnected } from "../connection/store.svelte";
import { layout, loadLayout, rememberProfile } from "../layout/store.svelte";

export const config = $state({
  snap: null as ConfigSnapshot | null,
  selectedProfileId: "",
  loading: false,
});

export async function loadConfig() {
  config.loading = true;
  try {
    const snap = await rpc.call<ConfigSnapshot>("config.get");
    config.snap = snap;
    const ids = snap.profiles.map((p) => p.id);
    if (!ids.includes(config.selectedProfileId)) {
      config.selectedProfileId = ids.includes(layout.lastProfileId) ? layout.lastProfileId : (ids[0] ?? "");
    }
  } finally {
    config.loading = false;
  }
}

export function initConfig() {
  onConnected(async () => {
    if (!layout.loaded) await loadLayout();
    await loadConfig();
  });
}

export function selectProfile(id: string) {
  config.selectedProfileId = id;
  rememberProfile(id);
}

export function profileById(id: string): Profile | undefined {
  return config.snap?.profiles.find((p) => p.id === id);
}

export function projectById(id: string): Project | undefined {
  return config.snap?.projects.find((p) => p.id === id);
}

export function selectedProfile(): Profile | undefined {
  return profileById(config.selectedProfileId);
}
