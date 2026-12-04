// The design board: which canvas a tab is looking at, where its camera is,
// and the poll that lets a frame the agent just rewrote appear on its own.
//
// The canvases themselves are global (one folder under ~/.moa/canvas, shared
// by every session and project); what is per session is only which one this
// tab has open, because the work area belongs to the tab.
import { rpc } from "../../core/rpc";
import * as api from "./api";
import { clamp, fit, lay, type Camera, type Laid } from "./layout";
import { onSessionRemoved, activeSession } from "../tabs/store.svelte";

export interface Board {
  /** The canvas open in this tab, "" while the gallery shows. */
  canvas: string;
  page: number;
  doc: api.CanvasDoc | null;
  busy: boolean;
  error: string;
  /** The work area is showing the board, rather than chat or the terminal. */
  showing: boolean;
  cam: Camera;
  /** Which canvas and page the camera was set for, so switching page refits. */
  camFor: string;
}

const blank = (): Board => ({
  canvas: "",
  page: 0,
  doc: null,
  busy: false,
  error: "",
  showing: false,
  cam: { x: 0, y: 0, zoom: 1 },
  camFor: "",
});

export const canvas = $state({
  boards: {} as Record<string, Board>,
  listing: null as api.CanvasListing | null,
  listError: "",
});

const CLOSED: Board = Object.freeze(blank()) as Board;

/** The tab's board, made on first use. For actions only: a template reads it
 *  with boardOf, since state cannot be created while rendering. */
export function boardFor(id: string): Board {
  if (!canvas.boards[id]) canvas.boards[id] = blank();
  return canvas.boards[id];
}

export function boardOf(id: string): Board {
  return canvas.boards[id] ?? CLOSED;
}

/** The frames of the page in view, already placed. */
export function laidOut(b: Board): Laid {
  const page = b.doc?.pages[b.page];
  return lay((page?.frames ?? []).map((f) => ({ name: f.name, title: f.title, w: f.w, h: f.h })));
}

export function frameAt(b: Board, name: string): api.CanvasFrame | undefined {
  return b.doc?.pages[b.page]?.frames.find((f) => f.name === name);
}

/** The camera is window-local: where someone left off looking is a comfort,
 *  not work, so it stays out of the canvas folder and out of the daemon. */
const camKey = (canvasName: string, page: number) => `moa.canvasCam.${canvasName}/${page}`;

function loadCam(canvasName: string, page: number): Camera | null {
  try {
    const raw = localStorage.getItem(camKey(canvasName, page));
    if (!raw) return null;
    const c = JSON.parse(raw) as Camera;
    if (typeof c?.x !== "number" || typeof c?.y !== "number" || typeof c?.zoom !== "number") return null;
    return c;
  } catch {
    return null;
  }
}

export function saveCam(b: Board) {
  if (!b.canvas) return;
  try {
    localStorage.setItem(camKey(b.canvas, b.page), JSON.stringify(b.cam));
  } catch {
    // A full or blocked store costs the camera, never the board.
  }
}

export function setCam(id: string, cam: Camera, room: { w: number; h: number }) {
  const b = boardFor(id);
  b.cam = clamp(cam, laidOut(b).size, room);
  saveCam(b);
}

/** fitBoard puts the whole page in view. Also what a page with no camera of
 *  its own starts at. */
export function fitBoard(id: string, room: { w: number; h: number }) {
  const b = boardFor(id);
  b.cam = fit(laidOut(b).size, room);
  b.camFor = `${b.canvas}/${b.page}`;
  saveCam(b);
}

/** Called once a page is in view and the room is known: an unseen page is
 *  fitted, a page someone has looked at keeps where they left it. */
export function settleCam(id: string, room: { w: number; h: number }) {
  const b = boardFor(id);
  const want = `${b.canvas}/${b.page}`;
  if (b.camFor === want || !b.canvas) return;
  const saved = loadCam(b.canvas, b.page);
  b.cam = saved ? clamp(saved, laidOut(b).size, room) : fit(laidOut(b).size, room);
  b.camFor = want;
}

export async function refreshList() {
  try {
    canvas.listing = await api.listCanvases();
    canvas.listError = "";
  } catch (e) {
    canvas.listError = message(e);
  }
}

/** openCanvas puts a canvas in the tab's work area. page is a folder name or
 *  an index; an unknown one falls back to the first. */
export async function openCanvas(id: string, name: string, page = "") {
  const b = boardFor(id);
  b.canvas = name;
  b.showing = true;
  b.busy = !b.doc || b.doc.name !== name;
  b.error = "";
  try {
    const doc = await api.readCanvas(name);
    b.doc = doc;
    const at = page ? doc.pages.findIndex((p) => p.name === page) : -1;
    b.page = at >= 0 ? at : 0;
    b.camFor = "";
  } catch (e) {
    b.error = message(e);
    b.doc = null;
  } finally {
    b.busy = false;
  }
}

export function showPage(id: string, page: number) {
  const b = boardFor(id);
  if (page === b.page) return;
  b.page = page;
  b.camFor = "";
}

/** closeBoard leaves the canvas and goes back to the gallery; hideBoard only
 *  stops it taking the work area, so the tab can come back to it. */
export function closeBoard(id: string) {
  const b = boardFor(id);
  b.canvas = "";
  b.doc = null;
  b.error = "";
}

export function showBoard(id: string, showing: boolean) {
  boardFor(id).showing = showing;
}

/** reread picks up what the agent wrote. Nothing watches the filesystem: the
 *  agent is what changes these files and it prints while it does, so the
 *  board reads the canvas again every couple of seconds while it shows — the
 *  bargain the Files panel and the Browser pane's port list already make. */
export async function reread(id: string) {
  const b = boardOf(id);
  if (!b.canvas || b.busy) return;
  try {
    const doc = await api.readCanvas(b.canvas);
    const live = boardFor(id);
    if (live.canvas !== doc.name) return; // the tab moved on while we asked
    if (same(live.doc, doc)) return;
    live.doc = doc;
    if (live.page >= doc.pages.length) live.page = Math.max(0, doc.pages.length - 1);
  } catch {
    // A canvas deleted underneath shows its last state until the tab leaves.
  }
}

/** same answers whether anything the board draws has changed, so an
 *  untouched canvas never re-renders every two seconds. */
function same(a: api.CanvasDoc | null, b: api.CanvasDoc): boolean {
  if (!a || a.name !== b.name || a.pages.length !== b.pages.length) return false;
  for (let i = 0; i < a.pages.length; i++) {
    const x = a.pages[i];
    const y = b.pages[i];
    if (x.name !== y.name || x.frames.length !== y.frames.length) return false;
    for (let j = 0; j < x.frames.length; j++) {
      const f = x.frames[j];
      const g = y.frames[j];
      if (f.name !== g.name || f.modified !== g.modified || f.w !== g.w || f.h !== g.h || f.title !== g.title) return false;
    }
  }
  return true;
}

function message(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

/** An agent asking for a canvas: it may put one on the board, because on the
 *  canvas the agent is the author and the user the audience. What it may not
 *  do is take the work area away from something the user chose to look at —
 *  a tab in the middle of a terminal keeps it, and the board waits there. */
async function onRequest(r: { id: string; sessionId: string; action: string; args?: string[] }) {
  try {
    if (r.action !== "show") throw new Error(`unknown canvas action ${r.action}`);
    const id = r.sessionId;
    const [name, page] = r.args ?? [];
    await openCanvas(id, name, page);
    const b = boardOf(id);
    if (b.error) throw new Error(b.error);
    // Only the tab the user is in can show anything. A window with no tab
    // in front, or one in front of another session, must not be told the
    // board is on screen when it is not: an agent that believes that goes
    // on to talk about a design nobody is looking at.
    const active = activeSession();
    b.showing = !!active && active.id === id;
    await rpc.call("canvas.reply", {
      id: r.id,
      text: b.showing
        ? `showing ${name} in moa's window`
        : `${name} is ready in its tab, but that tab is not the one in front, so it did not take the window from the user`,
    });
  } catch (e) {
    await rpc.call("canvas.reply", { id: r.id, error: message(e) }).catch(() => {});
  }
}

export function initCanvas() {
  rpc.on("canvas.request", (r: { id: string; sessionId: string; action: string; args?: string[] }) => void onRequest(r));
  onSessionRemoved((id) => {
    delete canvas.boards[id];
  });
}
