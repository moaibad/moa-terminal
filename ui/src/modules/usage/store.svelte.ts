import { rpc } from "../../core/rpc";
import type { ProfileUsage } from "../../core/types";
import { onConnected } from "../connection/store.svelte";

export const usage = $state({ byProfile: {} as Record<string, ProfileUsage>, refreshing: false });

function apply(list: ProfileUsage[]) {
  const next: Record<string, ProfileUsage> = {};
  // windows is null when a provider's first poll failed.
  for (const u of list ?? []) next[u.profileId] = { ...u, windows: u.windows ?? [] };
  usage.byProfile = next;
  usage.refreshing = false;
}

export function initUsage() {
  rpc.on("usage.updated", apply);
  onConnected(async () => apply(await rpc.call<ProfileUsage[]>("usage.get")));
}

export function refreshUsage(profileId: string) {
  usage.refreshing = true;
  void rpc.call("usage.refresh", { profileId }).catch(() => (usage.refreshing = false));
  setTimeout(() => (usage.refreshing = false), 60000);
}
