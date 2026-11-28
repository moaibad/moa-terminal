// Tool input and output as people read them.

/** The marker providers.Truncate (Go) puts where it cut. */
const CUT = "\n… (truncated)";

export function splitTruncated(s: string): { text: string; truncated: boolean } {
  return s.endsWith(CUT) ? { text: s.slice(0, -CUT.length), truncated: true } : { text: s, truncated: false };
}

function indent(s: string): string {
  return s
    .split("\n")
    .map((l) => "  " + l)
    .join("\n");
}

/** Tool input (JSON) as "key: value" lines, with a multi-line string's
 *  real line breaks instead of "\n". Input cut off by the daemon is no
 *  longer valid JSON: its escapes are undone as text. */
export function readableInput(input: string): string {
  const t = input.trim();
  if (!t.startsWith("{")) return input;
  let v: unknown;
  try {
    v = JSON.parse(t);
  } catch {
    return input.replace(/\\(["\\nt])/g, (_, c: string) => (c === "n" ? "\n" : c === "t" ? "\t" : c));
  }
  if (!v || typeof v !== "object" || Array.isArray(v)) return input;
  const lines: string[] = [];
  for (const [k, val] of Object.entries(v as Record<string, unknown>)) {
    if (typeof val === "string") lines.push(val.includes("\n") ? `${k}:\n${indent(val)}` : `${k}: ${val}`);
    else lines.push(`${k}: ${JSON.stringify(val, null, 2)}`);
  }
  return lines.join("\n");
}
