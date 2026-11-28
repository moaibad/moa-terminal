// The order of the tab bar, which the user can change by dragging. The
// daemon lists sessions in the order they were created; the window keeps its
// own order (by session id) across restarts of the window and the daemon.

/** Sorts items by their place in `order`; ones it doesn't know keep their
 *  relative order after the known ones. */
export function sortByOrder<T extends { id: string }>(items: T[], order: string[]): T[] {
  const rank = new Map(order.map((id, i) => [id, i]));
  return items
    .map((it, i) => ({ it, i, r: rank.get(it.id) ?? Number.MAX_SAFE_INTEGER }))
    .sort((a, b) => a.r - b.r || a.i - b.i)
    .map((x) => x.it);
}

/** Where a tab dropped on `target` lands: before it when dropped on its left
 *  half, else after. Returns the new index of the dragged tab in a list
 *  without it, or -1 when nothing moves. */
export function dropIndex(ids: string[], dragged: string, target: string, before: boolean): number {
  const rest = ids.filter((id) => id !== dragged);
  const t = rest.indexOf(target);
  if (dragged === target || t < 0 || rest.length === ids.length) return -1;
  const at = before ? t : t + 1;
  const next = [...rest];
  next.splice(at, 0, dragged);
  return next.every((id, i) => id === ids[i]) ? -1 : at;
}
