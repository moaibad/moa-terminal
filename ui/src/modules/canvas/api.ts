// The daemon's canvas module, as the board calls it. A canvas is a folder
// under ~/.moa/canvas; the frames themselves are loaded straight from the
// canvas server's origin, not through here.
import { rpc } from "../../core/rpc";

export interface CanvasFrame {
  name: string;
  title: string;
  w: number;
  h: number;
  /** Relative to the canvas root: canvas/page/file. */
  path: string;
  /** Ready to put in an iframe; "" when the server did not start. */
  url: string;
  /** mtime in ms: what tells the board a frame was rewritten. */
  modified: number;
}

export interface CanvasPage {
  name: string;
  title: string;
  frames: CanvasFrame[];
}

export interface CanvasDoc {
  name: string;
  title: string;
  origin: string;
  pages: CanvasPage[];
  modified: number;
}

export interface CanvasSummary {
  name: string;
  title: string;
  pages: number;
  frames: number;
  modified: number;
  /** The project that last worked in it, if any. */
  project?: string;
}

export interface CanvasListing {
  canvases: CanvasSummary[];
  root: string;
  origin: string;
}

export interface CanvasMade {
  canvas: string;
  page?: string;
  dir: string;
  url?: string;
}

export const listCanvases = () => rpc.call<CanvasListing>("canvas.list");

export const readCanvas = (name: string) => rpc.call<CanvasDoc>("canvas.read", { name });

export const newCanvas = (title: string, sessionId: string, separate = false) =>
  rpc.call<CanvasMade>("canvas.new", { title, sessionId, separate });

export const newPage = (canvas: string, title: string, sessionId: string) =>
  rpc.call<CanvasMade>("canvas.new", { canvas, title, sessionId, page: true });
