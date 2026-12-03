// The Folder panel's Git tab, and the branch strip over the chat bar, per
// session. Like the Files tab it polls rather than watches: the agent in
// the tab commits and switches branches itself, and git has no cheap way
// to be told about it.
import { onSessionRemoved } from "../tabs/store.svelte";
import * as api from "./api";

export interface Repo {
  state: api.GitState | null;
  branches: api.GitBranch[];
  log: api.GitCommit[];
  /** Which paths the user ticked for the next commit. */
  staging: boolean;
  busy: string; // the action running, "" when none
  output: string; // what git last printed
  error: string;
  message: string; // the commit message being typed
  loaded: boolean;
}

const blank = (): Repo => ({ state: null, branches: [], log: [], staging: false, busy: "", output: "", error: "", message: "", loaded: false });

export const repos = $state({ by: {} as Record<string, Repo> });

const CLOSED: Repo = Object.freeze(blank()) as Repo;

export function repoFor(id: string): Repo {
  if (!repos.by[id]) repos.by[id] = blank();
  return repos.by[id];
}

export function repoOf(id: string): Repo {
  return repos.by[id] ?? CLOSED;
}

// Both the Git tab and the branch strip poll, and they are often both on
// screen. One read at a time per session is plenty: the second caller
// waits for the first instead of running git twice.
const reading: Record<string, Promise<void> | undefined> = {};

/** Reads the state. Quiet on failure: a folder that is no repository is
 *  an ordinary thing, and the tab says so rather than showing an error. */
export function refresh(id: string): Promise<void> {
  return (reading[id] ??= read(id).finally(() => delete reading[id]));
}

async function read(id: string) {
  const r = repoFor(id);
  try {
    r.state = await api.state(id);
    r.error = "";
  } catch (e) {
    r.state = null;
    r.error = message(e);
  } finally {
    r.loaded = true;
  }
}

export async function loadBranches(id: string) {
  const r = repoFor(id);
  try {
    const b = await api.branches(id);
    r.branches = b.branches;
  } catch (e) {
    r.error = message(e);
  }
}

export async function loadLog(id: string) {
  const r = repoFor(id);
  try {
    r.log = await api.log(id, 20);
  } catch {
    r.log = [];
  }
}

/** Runs one git action, keeping the panel honest about what is happening
 *  and about what git said when it refused. */
async function act(id: string, what: string, run: () => Promise<api.GitDone>) {
  const r = repoFor(id);
  if (r.busy) return;
  r.busy = what;
  r.error = "";
  try {
    const done = await run();
    r.state = done.state;
    r.output = done.output ?? "";
  } catch (e) {
    r.error = message(e);
  } finally {
    r.busy = "";
  }
}

export const stage = (id: string, paths: string[], on: boolean) => act(id, on ? "stage" : "unstage", () => api.stage(id, paths, on));
export const discard = (id: string, paths: string[]) => act(id, "discard", () => api.discard(id, paths));
export const fetch = (id: string) => act(id, "fetch", () => api.fetch(id));
export const pull = (id: string) => act(id, "pull", () => api.pull(id));
export const push = (id: string) => act(id, "push", () => api.push(id));

export async function commit(id: string, alsoPush: boolean) {
  const r = repoFor(id);
  const msg = r.message.trim();
  if (!msg) return;
  await act(id, alsoPush ? "commit and push" : "commit", () => api.commit(id, msg, alsoPush));
  if (!r.error) {
    r.message = "";
    void loadLog(id);
  }
}

export async function switchTo(id: string, branch: string, create = false, from = "") {
  await act(id, "switch", () => api.switchTo(id, branch, create, from));
  const r = repoFor(id);
  if (!r.error) {
    void loadBranches(id);
    void loadLog(id);
  }
}

/** The paths the Commit button will put in: what git already has staged. */
export function staged(r: Repo): string[] {
  return (r.state?.changes ?? []).filter((c) => c.staged).map((c) => c.path);
}

export function message(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

export function initGit() {
  onSessionRemoved((id) => {
    delete repos.by[id];
  });
}
