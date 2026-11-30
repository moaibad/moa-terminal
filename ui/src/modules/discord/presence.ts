// The Discord presence as the daemon describes it (proto/discord.go), and
// the text the settings dialog shows for it.

export type DiscordShow = "project" | "title" | "custom" | "none";
export type DiscordProvider = "claude" | "opencode" | "agy" | "shell";

/** The harnesses Discord has a logo for, as the daemon names them. */
export const harnessNames: Record<DiscordProvider, string> = {
  claude: "Claude Code", opencode: "OpenCode", agy: "Antigravity", shell: "Terminal",
};
export interface DiscordButton { label: string; url: string }
export interface DiscordSettings {
  enabled: boolean; show: DiscordShow; hideModel?: boolean; hideState?: boolean;
  /** "" : the model is the provider logo's tooltip; "status": in the status line. */
  modelIn?: "" | "status";
  /** "": the real number of sessions; "fixed": sessionCount; "hidden". */
  sessions?: "" | "fixed" | "hidden"; sessionCount?: number;
  /** Minutes added to the elapsed timer. */
  elapsedOffset?: number;
  /** Replacements: "" keeps the session's own. provider "none" shows no logo. */
  modelName?: string; provider?: "" | DiscordProvider | "none"; harnessName?: string;
  /** "": the harness is named in the logo's tooltip; "status": in the status line too; "hidden": nowhere. */
  harnessIn?: "" | "status" | "hidden";
  /** The first line when show is "custom". */
  detailsText?: string;
  /** Keep a presence while the window is open and no session runs. */
  showIdle?: boolean;
  hiddenProjects: string[]; buttons: DiscordButton[];
}
export interface DiscordPreview {
  details?: string; state?: string; provider?: string; smallText?: string; start?: number; buttons?: DiscordButton[];
}
export interface DiscordStatus { state: "off" | "dev" | "connecting" | "noDiscord" | "connected" | "error"; user?: string; error?: string }
export interface DiscordSnapshot { settings: DiscordSettings; status: DiscordStatus; preview: DiscordPreview | null }

/** One line for the connection, and whether it is good news. */
export function statusText(s: DiscordStatus): { text: string; tone: "ok" | "warn" | "idle" } {
  switch (s.state) {
    case "connected":
      return s.error ? { text: `Discord rejected the presence: ${s.error}`, tone: "warn" } : { text: `Connected as ${s.user || "you"}`, tone: "ok" };
    case "connecting":
      return { text: "Connecting to Discord…", tone: "idle" };
    case "noDiscord":
      return { text: "Discord is not running. moa connects once it opens.", tone: "warn" };
    case "error":
      return { text: s.error || "Discord refused the connection", tone: "warn" };
    case "dev":
      return { text: "A dev daemon never connects to Discord", tone: "idle" };
  }
  return { text: "Off", tone: "idle" };
}

/** Discord's "elapsed" timer: 05:09, or 1:02:03 past an hour. */
export function elapsed(startSec: number, nowMs: number): string {
  const total = Math.max(0, Math.floor(nowMs / 1000) - startSec);
  const h = Math.floor(total / 3600), m = Math.floor((total % 3600) / 60), s = total % 60;
  const pad = (n: number) => String(n).padStart(2, "0");
  return h ? `${h}:${pad(m)}:${pad(s)}` : `${pad(m)}:${pad(s)}`;
}

/** The two button slots the dialog edits, filled from the saved ones. */
export function buttonSlots(saved: DiscordButton[]): DiscordButton[] {
  const out = saved.slice(0, 2).map((b) => ({ ...b }));
  while (out.length < 2) out.push({ label: "", url: "" });
  return out;
}

/** The timer offset as the dialog edits it: whole hours and minutes. */
export function offsetParts(min = 0): { h: number; m: number } {
  return { h: Math.floor(min / 60), m: min % 60 };
}

/** Hours and minutes as typed, back to minutes: blanks are 0, minutes past
 *  59 carry into hours, and the total stays within 0..999 hours. */
export function offsetMinutes(h: number, m: number): number {
  const n = (v: number) => (Number.isFinite(v) ? Math.max(0, Math.floor(v)) : 0);
  return Math.min(n(h) * 60 + n(m), 999 * 60);
}

/** A typed session count, kept to what the daemon takes (1..999). */
export function sessionCount(v: number): number {
  return Number.isFinite(v) ? Math.min(999, Math.max(1, Math.floor(v))) : 1;
}
