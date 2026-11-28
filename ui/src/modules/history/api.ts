import { rpc } from "../../core/rpc";
import type { HistoryEntry } from "../../core/types";

export function listHistory(projectId: string, profileId: string, limit = 0, query = ""): Promise<HistoryEntry[]> {
  return rpc.call<HistoryEntry[]>("history.list", { projectId, profileId, limit, query });
}

export function relTime(iso: string): string {
  const t = Date.parse(iso);
  if (!t) return "";
  const s = Math.max(0, (Date.now() - t) / 1000);
  if (s < 60) return "baru saja";
  if (s < 3600) return `${Math.floor(s / 60)}m`;
  if (s < 86400) return `${Math.floor(s / 3600)}j`;
  if (s < 86400 * 30) return `${Math.floor(s / 86400)}h`;
  return new Date(t).toLocaleDateString("id-ID", { day: "numeric", month: "short" });
}
