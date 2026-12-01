// The chat's activity line ("Running npm test · 40s"): what the agent is
// doing now and for how long, read from the transcript and the busy flag.
// It keeps no runtime imports, so node's tests run it as is: how a running
// call reads is passed in (toolline.ts's nowLabel).
import type { Message, ToolBlock } from "../../core/types";

/** How a running call reads when nobody says otherwise. */
const plainName = (t: ToolBlock) => (t.title || t.name || "Working").trim();

/** Busy shorter than this is not shown: a TUI starting up, or redrawing,
 *  prints a burst of output that agy and opencode report as busy. */
export const DEBOUNCE_MS = 800;
/** Idle gaps shorter than this belong to the same turn: agy and opencode
 *  are "busy" only while output flows, which can pause mid-turn. */
export const GAP_MS = 3000;
/** Agent transcript times and the UI's clock may disagree a little. */
const SKEW_MS = 1000;

/** A tab's busy history, kept client side. */
export interface BusyTrack {
  busy: boolean;
  /** When the current (or last) busy stretch began. */
  since: number;
  /** When busy last went false. */
  idleFrom: number;
  /** Nothing before this belongs to the current turn. */
  floor: number;
}

/** Updates a tab's busy history with its current busy flag. openedAt is
 *  when the tab started (a floor for its first turn). */
export function track(t: BusyTrack | undefined, busy: boolean, now: number, openedAt: number): BusyTrack {
  if (!t) return { busy, since: now, idleFrom: busy ? 0 : now, floor: openedAt };
  if (busy === t.busy) return t;
  if (!busy) return { ...t, busy, idleFrom: now };
  if (now - t.idleFrom < GAP_MS) return { ...t, busy }; // the same turn
  return { busy, since: now, idleFrom: t.idleFrom, floor: t.idleFrom };
}

/** What the agent is doing: its running call as `name` words it ("Editing
 *  ui/foo.ts"), else "Thinking". Only messages after the last user message
 *  are this turn's. */
export function activityLabel(messages: Message[], name: (t: ToolBlock) => string = plainName): string {
  for (let i = messages.length - 1; i >= 0; i--) {
    const m = messages[i];
    if (m.role === "user") break;
    if (m.role !== "assistant") continue;
    const blocks = m.blocks ?? [];
    for (let j = blocks.length - 1; j >= 0; j--) {
      const tool = blocks[j].kind === "tool" ? blocks[j].tool : undefined;
      if (tool?.status === "running") return name(tool);
    }
    break; // only the latest assistant message speaks for now
  }
  return "Thinking";
}

/** When the current turn began: its user message when that was sent within
 *  the turn (confirmed), else when busy began. */
export function turnStart(messages: Message[], t: BusyTrack): { at: number; confirmed: boolean } {
  for (let i = messages.length - 1; i >= 0; i--) {
    if (messages[i].role !== "user") continue;
    const at = Date.parse(messages[i].time ?? "");
    if (Number.isFinite(at) && at >= t.floor - SKEW_MS) return { at: Math.min(at, t.since), confirmed: true };
    break;
  }
  return { at: t.since, confirmed: false };
}

/** "12s", "3m 05s", "1h 02m". */
export function formatElapsed(ms: number): string {
  const s = Math.max(0, Math.floor(ms / 1000));
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}m ${String(s % 60).padStart(2, "0")}s`;
  return `${Math.floor(m / 60)}h ${String(m % 60).padStart(2, "0")}m`;
}

/** The line to show, or null while idle or still debouncing. A turn the
 *  transcript confirms with its user message shows at once. */
export function activityLine(messages: Message[], t: BusyTrack | undefined, now: number, name?: (t: ToolBlock) => string): { label: string; elapsed: string } | null {
  if (!t?.busy) return null;
  const start = turnStart(messages, t);
  if (!start.confirmed && now - t.since < DEBOUNCE_MS) return null;
  return { label: activityLabel(messages, name), elapsed: formatElapsed(now - start.at) };
}
