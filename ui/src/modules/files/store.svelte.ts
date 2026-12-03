// The Folder panel's Files tab per session: which folders are open, what
// each holds, and the one file shown in the work area.
//
// Nothing here watches the filesystem. The agent in the tab is the one
// changing these files, and it prints while it does, so the panel reads
// the folders it has open again every few seconds while it shows — the
// same bargain the Browser pane's port list makes.
import { onSessionRemoved } from "../tabs/store.svelte";
import * as api from "./api";
import { rows as project } from "./tree";

export type { Row } from "./tree";

export interface OpenFile {
  path: string;
  text: string; // what the box holds
  saved: string; // what was last read or written, to tell a change from none
  modified: string; // the daemon's mtime, sent back as Unless on a save
  binary: boolean;
  truncated: boolean;
  /** The file moved on under the editor: the agent wrote it too. */
  stale: boolean;
  busy: boolean;
  error: string;
  /** The work area is showing it, rather than the chat or the terminal. */
  showing: boolean;
}

export interface Folder {
  dirs: Record<string, api.DirEntry[]>; // listing, by folder path ("" is the root)
  open: Record<string, boolean>; // folders the user opened
  loading: Record<string, boolean>;
  truncated: Record<string, boolean>;
  selected: string;
  error: string;
  file: OpenFile | null;
}

const blank = (): Folder => ({ dirs: {}, open: { "": true }, loading: {}, truncated: {}, selected: "", error: "", file: null });

export const folders = $state({ panes: {} as Record<string, Folder> });

const CLOSED: Folder = Object.freeze(blank()) as Folder;

/** The session's folder state, made on first use. For actions only: a
 *  template reads it with folderOf, since state cannot be created while
 *  rendering. */
export function folderFor(id: string): Folder {
  if (!folders.panes[id]) folders.panes[id] = blank();
  return folders.panes[id];
}

export function folderOf(id: string): Folder {
  return folders.panes[id] ?? CLOSED;
}

/** The tree as one flat list; the projection itself is in tree.ts. */
export function rows(f: Folder) {
  return project(f);
}

async function load(id: string, dir: string) {
  const f = folderFor(id);
  f.loading[dir] = true;
  try {
    const l = await api.listDir(id, dir);
    f.dirs[dir] = l.entries;
    f.truncated[dir] = !!l.truncated;
    f.error = "";
  } catch (e) {
    f.error = message(e);
    delete f.open[dir];
  } finally {
    delete f.loading[dir];
  }
}

export function openFolder(id: string, dir: string) {
  const f = folderFor(id);
  f.open[dir] = true;
  if (!f.dirs[dir]) void load(id, dir);
}

export function toggleFolder(id: string, dir: string) {
  const f = folderFor(id);
  if (f.open[dir]) {
    delete f.open[dir];
    return;
  }
  openFolder(id, dir);
}

/** Reads every folder that is open again. Cheap: one listing per open
 *  folder, and the agent only ever has a few of them open. */
export async function refresh(id: string) {
  const f = folderFor(id);
  await Promise.all(Object.keys(f.open).map((dir) => load(id, dir)));
  const file = f.file;
  if (file && !file.busy) await reread(id, file);
}

// ---- the one open file ----

export async function openFile(id: string, path: string) {
  const f = folderFor(id);
  f.selected = path;
  f.file = { path, text: "", saved: "", modified: "", binary: false, truncated: false, stale: false, busy: true, error: "", showing: true };
  const file = f.file;
  try {
    const c = await api.readFile(id, path);
    file.text = c.text ?? "";
    file.saved = file.text;
    file.modified = c.modified ?? "";
    file.binary = !!c.binary;
    file.truncated = !!c.truncated;
  } catch (e) {
    file.error = message(e);
  } finally {
    file.busy = false;
  }
}

/** Reads the open file again. An unchanged file costs one round trip and
 *  no text at all (the daemon answers Same); a changed one is taken
 *  straight in when nothing was typed, and only flagged when it was, so
 *  the agent's work and the user's never overwrite each other silently. */
async function reread(id: string, file: OpenFile) {
  if (file.binary) return;
  try {
    const c = await api.readFile(id, file.path, file.modified || undefined);
    if (c.same) return;
    if (file.text === file.saved) {
      file.text = c.text ?? "";
      file.saved = file.text;
      file.modified = c.modified ?? "";
      file.stale = false;
      return;
    }
    file.stale = true;
  } catch {
    // The file may have been deleted under the panel; the tree will say so.
  }
}

export function closeFile(id: string) {
  folderFor(id).file = null;
}

export function showFile(id: string, showing: boolean) {
  const f = folderFor(id);
  if (f.file) f.file.showing = showing;
}

export async function saveFile(id: string, force = false) {
  const f = folderFor(id);
  const file = f.file;
  if (!file || file.busy) return;
  file.busy = true;
  file.error = "";
  try {
    const w = await api.writeFile(id, file.path, file.text, file.modified || undefined, force);
    file.saved = file.text;
    file.modified = w.modified ?? "";
    file.stale = false;
    await refreshDirOf(id, file.path);
  } catch (e) {
    const msg = message(e);
    // The daemon refuses a save onto a file that moved on; that is an
    // offer to reload or overwrite, not a failure.
    if (msg.includes("changed on disk")) file.stale = true;
    else file.error = msg;
  } finally {
    file.busy = false;
  }
}

/** Takes the file as it is on disk now, dropping what was typed. */
export async function reloadFile(id: string) {
  const f = folderFor(id);
  if (!f.file) return;
  const path = f.file.path;
  await openFile(id, path);
}

// ---- making, renaming, removing ----

export async function change(id: string, kind: api.Change, path: string, name?: string): Promise<string> {
  const f = folderFor(id);
  const to = await api.changeFile(id, kind, path, name);
  f.error = "";
  await refreshDirOf(id, path);
  if (to.path) await refreshDirOf(id, to.path);
  if (f.file && (f.file.path === path || f.file.path.startsWith(path + "/"))) {
    if (kind === "delete") f.file = null;
    else if (kind === "rename" && to.path) f.file.path = to.path;
  }
  return to.path;
}

/** Re-lists the folder a path sits in, so a new or renamed entry shows
 *  without waiting for the next poll. */
async function refreshDirOf(id: string, path: string) {
  const i = path.lastIndexOf("/");
  const dir = i < 0 ? "" : path.slice(0, i);
  const f = folderFor(id);
  if (f.dirs[dir] || dir === "") await load(id, dir);
}

export function message(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

export function initFiles() {
  onSessionRemoved((id) => {
    delete folders.panes[id];
  });
}
