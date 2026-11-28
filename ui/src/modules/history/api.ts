import { rpc } from "../../core/rpc";
import type { HistoryEntry, Profile } from "../../core/types";

/** A past conversation and the profile it belongs to. */
export interface ProfileEntry { entry: HistoryEntry; profile: Profile }

/** Every profile's history for a project, newest first. A provider that
 *  fails (e.g. its CLI is missing) is left out instead of hiding the rest. */
export async function listAllHistory(projectId: string, profiles: Profile[], limit = 0, query = ""): Promise<ProfileEntry[]> {
  const lists = await Promise.all(
    profiles
      .filter((p) => p.capabilities.history)
      .map((p) =>
        listHistory(projectId, p.id, limit, query)
          .then((es) => es.map((entry) => ({ entry, profile: p })))
          .catch(() => [] as ProfileEntry[]),
      ),
  );
  const all = lists.flat().sort((a, b) => (Date.parse(b.entry.updatedAt) || 0) - (Date.parse(a.entry.updatedAt) || 0));
  return limit > 0 ? all.slice(0, limit) : all;
}

export function listHistory(projectId: string, profileId: string, limit = 0, query = ""): Promise<HistoryEntry[]> {
  return rpc.call<HistoryEntry[]>("history.list", { projectId, profileId, limit, query });
}

export function deleteHistory(projectId: string, profileId: string, id: string): Promise<void> {
  return rpc.call("history.delete", { projectId, profileId, id });
}

export function renameHistory(projectId: string, profileId: string, id: string, title: string): Promise<void> {
  return rpc.call("history.rename", { projectId, profileId, id, title });
}

export function relTime(iso: string): string {
  const t = Date.parse(iso);
  if (!t) return "";
  const s = Math.max(0, (Date.now() - t) / 1000);
  if (s < 60) return "now";
  if (s < 3600) return `${Math.floor(s / 60)}m`;
  if (s < 86400) return `${Math.floor(s / 3600)}h`;
  if (s < 86400 * 30) return `${Math.floor(s / 86400)}d`;
  return new Date(t).toLocaleDateString("en-US", { day: "numeric", month: "short" });
}
