import { rpc } from "../../core/rpc";
import type { HistoryEntry } from "../../core/types";

export function listHistory(projectId: string, profileId: string, limit = 0, query = ""): Promise<HistoryEntry[]> {
  return rpc.call<HistoryEntry[]>("history.list", { projectId, profileId, limit, query });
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
