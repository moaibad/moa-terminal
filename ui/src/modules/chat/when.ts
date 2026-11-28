/** A message's time for a hover: the clock today, the date before. */
export function when(t?: string, now = new Date()): string {
  const d = t ? new Date(t) : null;
  if (!d || isNaN(d.getTime())) return "";
  return d.toDateString() === now.toDateString() ? d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }) : d.toLocaleString([], { dateStyle: "medium", timeStyle: "short" });
}
