import type { UsageWindow } from "../../core/types";

/** Time until a window resets: "4d 20h", "3h 5m", "28m"; "" when unknown. */
export function untilReset(iso?: string, now = Date.now()): string {
  if (!iso) return "";
  const ms = Date.parse(iso) - now;
  if (!(ms > 0)) return "";
  const h = Math.floor(ms / 3600000);
  const m = Math.floor((ms % 3600000) / 60000);
  return h >= 24 ? `${Math.floor(h / 24)}d ${h % 24}h` : h > 0 ? `${h}h ${m}m` : `${m}m`;
}

/** Percent left. Bars always show what is left, so every provider reads the
 *  same way whether it reports used or remaining. */
export function left(w: UsageWindow): number {
  const v = w.kind === "used" ? 100 - w.pct : w.pct;
  return Math.max(0, Math.min(100, Math.round(v)));
}

/** Windows grouped by their group name (agy: per model family), in order. */
// Window lists may be null: the daemon sends that when a provider's first
// poll failed.
export function grouped(ws: UsageWindow[] | null | undefined): [string, UsageWindow[]][] {
  const out = new Map<string, UsageWindow[]>();
  for (const w of ws ?? []) {
    if (!out.has(w.group)) out.set(w.group, []);
    out.get(w.group)!.push(w);
  }
  return [...out.entries()];
}

/** The tightest limit: the smallest percent left of the enabled windows. */
export function tightest(ws: UsageWindow[] | null | undefined): number | null {
  const vals = (ws ?? []).filter((w) => !w.disabled).map(left);
  return vals.length ? Math.min(...vals) : null;
}
