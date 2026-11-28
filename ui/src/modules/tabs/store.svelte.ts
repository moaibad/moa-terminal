import { rpc } from "../../core/rpc";
import type { Session, SessionCreateReply, SessionMode } from "../../core/types";
import { onConnected } from "../connection/store.svelte";
import { choiceFor, type Choice } from "../models/store.svelte";
import { usable } from "../permissions/options";
import { config, profileById } from "../profiles/store.svelte";
import { dropIndex, sortByOrder } from "./order";

export type View = "chat" | "terminal";

export const tabs = $state({
  sessions: [] as Session[],
  activeId: "",
  views: loadViews(),
  error: "",
  busyCreate: false,
});

const removeHooks: Array<(id: string) => void> = [];

/** Other modules clean up per-session state here. */
export function onSessionRemoved(fn: (id: string) => void) {
  removeHooks.push(fn);
}

function loadViews(): Record<string, View> {
  try {
    return JSON.parse(localStorage.getItem("moa.views") ?? "{}");
  } catch {
    return {};
  }
}

function saveViews() {
  localStorage.setItem("moa.views", JSON.stringify(tabs.views));
}

function loadOrder(): string[] {
  try {
    const v = JSON.parse(localStorage.getItem("moa.tabOrder") ?? "[]");
    return Array.isArray(v) ? v.filter((x) => typeof x === "string") : [];
  } catch {
    return [];
  }
}

function saveOrder() {
  localStorage.setItem("moa.tabOrder", JSON.stringify(tabs.sessions.map((s) => s.id)));
}

/** Moves a dragged tab before or after another one. */
export function moveTab(dragged: string, target: string, before: boolean) {
  const at = dropIndex(tabs.sessions.map((s) => s.id), dragged, target, before);
  if (at < 0) return;
  const i = tabs.sessions.findIndex((s) => s.id === dragged);
  const [s] = tabs.sessions.splice(i, 1);
  tabs.sessions.splice(at, 0, s);
  saveOrder();
}

// Ids of closed tabs: a late update for one must not bring it back.
const gone = new Set<string>();

function upsert(s: Session) {
  if (gone.has(s.id)) return;
  const i = tabs.sessions.findIndex((x) => x.id === s.id);
  if (i >= 0) tabs.sessions[i] = s;
  else {
    tabs.sessions.push(s);
    saveOrder();
  }
}

function drop(id: string) {
  gone.add(id);
  const i = tabs.sessions.findIndex((x) => x.id === id);
  if (i < 0) return;
  tabs.sessions.splice(i, 1);
  saveOrder();
  delete tabs.views[id];
  saveViews();
  if (tabs.activeId === id) tabs.activeId = tabs.sessions[Math.min(i, tabs.sessions.length - 1)]?.id ?? "";
  for (const fn of removeHooks) fn(id);
}

export function initTabs() {
  rpc.on("session.created", upsert);
  rpc.on("session.updated", upsert);
  rpc.on("session.removed", (r: { id: string }) => drop(r.id));
  onConnected(async () => {
    // Read before upserting: each new tab saves the order it sees.
    const saved = loadOrder();
    const list = await rpc.call<Session[]>("session.list");
    const known = new Set(list.map((s) => s.id));
    for (const s of [...tabs.sessions]) if (!known.has(s.id)) drop(s.id);
    for (const s of list) upsert(s);
    // The bar keeps the order the user dragged it into.
    tabs.sessions = sortByOrder(tabs.sessions, saved);
    saveOrder();
    if (!tabs.activeId || !known.has(tabs.activeId)) tabs.activeId = list[list.length - 1]?.id ?? "";
  });
}

export function activeSession(): Session | undefined {
  return tabs.sessions.find((s) => s.id === tabs.activeId);
}

export function viewOf(id: string): View {
  const stored = tabs.views[id];
  if (stored) return stored;
  // A beta chat (agy, opencode: rebuilt from sources that lag or miss
  // turns) is not a tab's first view; the user can still switch to it.
  const s = tabs.sessions.find((x) => x.id === id);
  if (s && chatBeta(s)) return "terminal";
  return config.snap?.ui.defaultView ?? "chat";
}

/** Whether the tab's chat view is labelled beta. */
export function chatBeta(s: Session): boolean {
  return profileById(s.profileId)?.capabilities.transcriptBeta ?? false;
}

/** Whether the tab's agent has a chat view. Unknown (config not loaded
 *  yet) counts as no, so nothing offers a view that may not exist. */
export function chatSupported(s: Session): boolean {
  return profileById(s.profileId)?.capabilities.transcript ?? false;
}

/** The view the tab actually shows: agents without a chat view always
 *  show their terminal, whatever was stored. */
export function effectiveView(s: Session): View {
  return chatSupported(s) ? viewOf(s.id) : "terminal";
}

export function setView(id: string, v: View) {
  tabs.views[id] = v;
  saveViews();
}

export function toggleView(id: string) {
  setView(id, viewOf(id) === "chat" ? "terminal" : "chat");
}

export function activate(id: string) {
  tabs.activeId = id;
}

export function cycleTab(dir: 1 | -1) {
  const n = tabs.sessions.length;
  if (n < 2) return;
  const i = tabs.sessions.findIndex((s) => s.id === tabs.activeId);
  tabs.activeId = tabs.sessions[(i + dir + n) % n].id;
}

/** Opens a tab with the model/effort/permission mode last picked for the
 *  profile. A mode the profile can no longer launch with falls back to its
 *  default rather than failing. */
export async function openSession(projectId: string, profileId: string, mode: SessionMode, resumeId = "", choice?: Choice) {
  tabs.error = "";
  tabs.busyCreate = true;
  try {
    const c = choice ?? choiceFor(profileId);
    const { model, effort } = c;
    const permission = usable(profileById(profileId), c.permission ?? "");
    const r = await rpc.call<SessionCreateReply>("session.create", { projectId, profileId, mode, resumeId, model, effort, permission });
    upsert(r.session);
    tabs.activeId = r.session.id;
    return r.session;
  } catch (e) {
    tabs.error = e instanceof Error ? e.message : String(e);
  } finally {
    tabs.busyCreate = false;
  }
}

/** The built-in plain terminal (provider "shell"), and the project id of
 *  the user's home folder, where one without a project starts. */
export const TERMINAL_PROFILE = "terminal";
export const HOME_PROJECT = "_home";

/** Opens a plain terminal in a project's folder, or the home folder. */
export function openTerminal(projectId = "") {
  return openSession(projectId || HOME_PROJECT, TERMINAL_PROFILE, "new", "", { model: "", effort: "", permission: "" });
}

/** Moves tab `id` to position `at` (clamped), e.g. where the tab it
 *  replaces used to be. */
function placeAt(id: string, at: number) {
  const i = tabs.sessions.findIndex((x) => x.id === id);
  const want = Math.min(at, tabs.sessions.length - 1);
  if (want >= 0 && i >= 0 && i !== want) tabs.sessions.splice(want, 0, ...tabs.sessions.splice(i, 1));
  saveOrder();
}

/** The model/effort/permission mode a tab was launched with. */
function ownChoice(s: Session): Choice {
  return { model: s.model ?? "", effort: s.effort ?? "", permission: s.permission ?? "" };
}

/** Restarts a tab with another model/effort/permission mode, in the same
 *  place: a new session while there is no conversation yet, otherwise the
 *  same conversation resumed. What `picked` leaves out (a model pick has no
 *  permission) stays as the tab had it. */
export async function relaunch(s: Session, picked: Choice, resume: boolean) {
  if (resume && !s.agentSessionId) return;
  const choice: Choice = { ...picked, permission: picked.permission ?? s.permission ?? "" };
  const at = tabs.sessions.findIndex((x) => x.id === s.id);
  const view = viewOf(s.id);
  let next: Session | undefined;
  if (resume) {
    // The old tab must close first: the daemon focuses a conversation that
    // is still open instead of resuming it. If the resume then fails, the
    // conversation is reopened with the options it ran with, so a bad pick
    // doesn't cost the tab; the conversation stays in history either way.
    if (!(await closeSession(s.id))) return;
    next = await openSession(s.projectId, s.profileId, "resume", s.agentSessionId, choice);
    if (!next) {
      const why = tabs.error;
      next = await openSession(s.projectId, s.profileId, "resume", s.agentSessionId, ownChoice(s));
      tabs.error = next
        ? `Could not restart with the new settings (${why}). The conversation was reopened as it was.`
        : `Could not restart the conversation (${why}). Resume it from the project's history.`;
    }
  } else {
    // No conversation to lose: the old tab stays until the new one exists.
    next = await openSession(s.projectId, s.profileId, "new", "", choice);
    if (next && next.id !== s.id) await closeSession(s.id);
  }
  if (!next) return;
  placeAt(next.id, at);
  setView(next.id, view);
}

/** Closes a tab (stopping its agent). Returns false if the daemon refused. */
export async function closeSession(id: string): Promise<boolean> {
  try {
    await rpc.call("session.remove", { id });
    return true;
  } catch (e) {
    tabs.error = e instanceof Error ? e.message : String(e);
    return false;
  }
}

/** Restarts an exited tab in its place, with the options it ran with:
 *  resumes its conversation when we know it. */
export async function rerun(s: Session) {
  const at = tabs.sessions.findIndex((x) => x.id === s.id);
  const view = viewOf(s.id);
  const mode: SessionMode = s.agentSessionId ? "resume" : "continue";
  const next = await openSession(s.projectId, s.profileId, mode, s.agentSessionId, ownChoice(s));
  if (!next || next.id === s.id) return;
  await closeSession(s.id);
  placeAt(next.id, at);
  setView(next.id, view);
}
