// The daemon's files module, as the Folder panel calls it. Paths are
// relative to the session's project folder with forward slashes, and the
// daemon refuses any that would leave it.
import { rpc } from "../../core/rpc";

export interface DirEntry {
  name: string;
  dir?: boolean;
  size?: number;
  modified?: string;
  /** What git says: M, A, D, R, ?, U — on a folder, the roll-up below it. */
  status?: string;
  ignored?: boolean;
}

export interface DirListing {
  path: string;
  root: string;
  entries: DirEntry[];
  truncated?: boolean;
}

export interface FileContent {
  path: string;
  text?: string;
  size: number;
  modified?: string;
  binary?: boolean;
  truncated?: boolean;
  /** Nothing has touched it since the Unless that was sent. */
  same?: boolean;
}

export interface FileWritten {
  path: string;
  size: number;
  modified?: string;
}

export interface FileStat {
  path: string;
  dir?: boolean;
  size: number;
  files?: number;
  folders?: number;
  partial?: boolean;
}

export type Change = "newFile" | "newFolder" | "rename" | "duplicate" | "delete";

export const listDir = (sessionId: string, path = "") => rpc.call<DirListing>("files.dir", { sessionId, path });

export const readFile = (sessionId: string, path: string, unless?: string) =>
  rpc.call<FileContent>("files.read", { sessionId, path, unless });

export const writeFile = (sessionId: string, path: string, text: string, unless?: string, force = false) =>
  rpc.call<FileWritten>("files.write", { sessionId, path, text, unless, force });

export const changeFile = (sessionId: string, change: Change, path: string, name?: string) =>
  rpc.call<{ path: string }>("files.change", { sessionId, change, path, name });

export const statFile = (sessionId: string, path: string) => rpc.call<FileStat>("files.stat", { sessionId, path });
