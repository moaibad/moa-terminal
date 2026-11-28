// Rows of a diff view: each line with its kind and, when the agent said
// where the hunk is, its old and new line numbers.
import type { Diff } from "../../core/types";

export interface DiffRow {
  kind: "ctx" | "del" | "add" | "gap";
  text: string;
  old?: number;
  new?: number;
}

export function diffRows(d: Diff): DiffRow[] {
  const rows: DiffRow[] = [];
  if (d.hunks?.length) {
    d.hunks.forEach((h, i) => {
      if (i > 0) rows.push({ kind: "gap", text: "" });
      let o = h.oldStart;
      let n = h.newStart;
      const numbered = o > 0 || n > 0;
      for (const l of h.lines ?? []) {
        const mark = l[0];
        const text = l.slice(1);
        if (mark === "-") rows.push({ kind: "del", text, old: numbered ? o++ : undefined });
        else if (mark === "+") rows.push({ kind: "add", text, new: numbered ? n++ : undefined });
        else rows.push({ kind: "ctx", text, old: numbered ? o++ : undefined, new: numbered ? n++ : undefined });
      }
    });
    return rows;
  }
  // Without hunks: the old text removed, the new added.
  if (d.old) for (const l of d.old.split("\n")) rows.push({ kind: "del", text: l });
  for (const l of (d.new ?? "").split("\n")) rows.push({ kind: "add", text: l });
  return rows;
}

/** "+3 −1" for a diff's header. */
export function diffCounts(rows: DiffRow[]): { add: number; del: number } {
  let add = 0;
  let del = 0;
  for (const r of rows) {
    if (r.kind === "add") add++;
    else if (r.kind === "del") del++;
  }
  return { add, del };
}
