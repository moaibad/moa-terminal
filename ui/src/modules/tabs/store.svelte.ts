import { rpc } from "../../core/rpc";
import type { Session, SessionCreateReply, SessionMode } from "../../core/types";
import { onConnected } from "../connection/store.svelte";
import { choiceFor, type Choice } from "../models/store.svelte";
import { config } from "../profiles/store.svelte";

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

function upsert(s: Session) {
  const i = tabs.sessions.findIndex((x) => x.id === s.id);
  if (i >= 0) tabs.sessions[i] = s;
  else tabs.sessions.push(s);
}

function drop(id: string) {
  const i = tabs.sessions.findIndex((x) => x.id === id);
  if (i < 0) return;
  tabs.sessions.splice(i, 1);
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
    const list = await rpc.call<Session[]>("session.list");
    const known = new Set(list.map((s) => s.id));
    for (const s of [...tabs.sessions]) if (!known.has(s.id)) drop(s.id);
    for (const s of list) upsert(s);
    if (!tabs.activeId || !known.has(tabs.activeId)) tabs.activeId = list[list.length - 1]?.id ?? "";
  });
}

export function activeSession(): Session | undefined {
  return tabs.sessions.find((s) => s.id === tabs.activeId);
}

export function viewOf(id: string): View {
  return tabs.views[id] ?? config.snap?.ui.defaultView ?? "chat";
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

/** Opens a tab with the model/effort last picked for the profile. */
export async function openSession(projectId: string, profileId: string, mode: SessionMode, resumeId = "", choice?: Choice) {
  tabs.error = "";
  tabs.busyCreate = true;
  try {
    const { model, effort } = choice ?? choiceFor(profileId);
    const r = await rpc.call<SessionCreateReply>("session.create", { projectId, profileId, mode, resumeId, model, effort });
    upsert(r.session);
    tabs.activeId = r.session.id;
    return r.session;
  } catch (e) {
    tabs.error = e instanceof Error ? e.message : String(e);
  } finally {
    tabs.busyCreate = false;
  }
}

/** Restarts a tab that has no conversation yet with another model, in the
 *  same place. */
export async function relaunch(s: Session, choice: Choice) {
  const at = tabs.sessions.findIndex((x) => x.id === s.id);
  const view = viewOf(s.id);
  const next = await openSession(s.projectId, s.profileId, "new", "", choice);
  if (!next) return;
  const i = tabs.sessions.findIndex((x) => x.id === next.id);
  if (at >= 0 && i >= 0 && i !== at) tabs.sessions.splice(at, 0, ...tabs.sessions.splice(i, 1));
  setView(next.id, view);
  await closeSession(s.id);
}

export async function closeSession(id: string) {
  try {
    await rpc.call("session.remove", { id });
  } catch (e) {
    tabs.error = e instanceof Error ? e.message : String(e);
  }
}

/** Restart an exited tab: resume its conversation when we know it. */
export async function rerun(s: Session) {
  const mode: SessionMode = s.agentSessionId ? "resume" : "continue";
  await openSession(s.projectId, s.profileId, mode, s.agentSessionId);
  if (!tabs.error) await closeSession(s.id);
}
