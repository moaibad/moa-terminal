// Turning the folders that are open into the flat list of rows the panel
// draws. Kept out of the store so it can be tested on its own.
import type { DirEntry } from "./api";

export interface Row {
  path: string;
  name: string;
  depth: number;
  dir: boolean;
  open: boolean;
  status: string;
  ignored: boolean;
}

/** What the tree holds: one listing per folder path ("" is the project
 *  folder), and which folders the user has opened. */
export interface Opened {
  dirs: Record<string, DirEntry[]>;
  open: Record<string, boolean>;
}

/** The tree as one flat list, each row carrying its depth. A folder that
 *  is open but whose listing has not arrived yet simply has no children
 *  yet, so the row shows and fills in when the read lands. */
export function rows(t: Opened): Row[] {
  const out: Row[] = [];
  const walk = (dir: string, depth: number) => {
    // A listing that somehow pointed back at itself would loop forever.
    if (depth > 64) return;
    for (const e of t.dirs[dir] ?? []) {
      const path = dir ? `${dir}/${e.name}` : e.name;
      const open = !!e.dir && !!t.open[path];
      out.push({ path, name: e.name, depth, dir: !!e.dir, open, status: e.status ?? "", ignored: !!e.ignored });
      if (open) walk(path, depth + 1);
    }
  };
  walk("", 0);
  return out;
}
