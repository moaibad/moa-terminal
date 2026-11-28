import type { PermissionOption, Profile } from "../../core/types";

/** Whether the profile may launch in this mode: one that runs without
 *  asking needs the profile's skipPermissions. */
export function allowed(profile: Profile | undefined, o: PermissionOption): boolean {
  return !o.bypass || !!profile?.skipPermissions;
}

/** The mode a tab runs in: its own pick, else the profile's default (the
 *  last option when the profile skips permissions, else the first). Mirrors
 *  providers.PermissionFor. */
export function currentMode(profile: Profile | undefined, permission: string): PermissionOption | undefined {
  const opts = profile?.permissions ?? [];
  if (!opts.length) return undefined;
  if (!permission) return profile?.skipPermissions ? opts[opts.length - 1] : opts[0];
  return opts.find((o) => o.id === permission) ?? { id: permission, name: permission };
}

/** A remembered or earlier pick the profile can still launch with, else ""
 *  (its default), so a changed config doesn't make the tab fail to start. */
export function usable(profile: Profile | undefined, permission: string): string {
  const o = permission ? profile?.permissions?.find((x) => x.id === permission) : undefined;
  return o && allowed(profile, o) ? o.id : "";
}

export interface RestartState {
  running: boolean;
  /** The tab has (or may have) a conversation to resume. */
  started: boolean;
  /** Its transcript hasn't loaded, so whether it started is unknown. */
  unknown: boolean;
  busy: boolean;
  resumable: boolean;
}

/** Why the tab can't be restarted in another mode now, or "". The same
 *  rules as the model picker. */
export function restartBlock(s: RestartState): string {
  if (!s.running) return "The session has ended.";
  if (s.unknown) return "Loading the conversation. Try again in a moment.";
  if (s.busy) return "The agent is working. Pick again once it is done.";
  if (s.started && !s.resumable) return "This conversation can't be resumed yet. Try again in a moment.";
  return "";
}
