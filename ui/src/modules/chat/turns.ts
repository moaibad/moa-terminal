// How the conversation is laid out: consecutive assistant messages form one
// turn (claude writes one message per model response, so a turn with ten
// tool calls is ten messages), and runs of tool calls in a turn fold into
// one "Ran N tools" row.
import type { Block, Message, MessageStats, ToolBlock } from "../../core/types";

export type ChatItem =
  | { kind: "user" | "system"; key: string; message: Message }
  | { kind: "turn"; key: string; messages: Message[] };

export type BlockSegment = { kind: "block"; key: string; block: Block };
export type ToolsSegment = { kind: "tools"; key: string; items: BlockSegment[]; tools: ToolBlock[] };
export type Segment = BlockSegment | ToolsSegment;

function blank(b: Block): boolean {
  return (b.kind === "text" || b.kind === "thinking") && !b.text?.trim();
}

export function chatItems(messages: Message[]): ChatItem[] {
  const out: ChatItem[] = [];
  for (const m of messages) {
    if (m.role === "assistant") {
      if (!m.blocks?.length || m.blocks.every(blank)) continue;
      const last = out[out.length - 1];
      if (last?.kind === "turn") last.messages.push(m);
      else out.push({ kind: "turn", key: m.id, messages: [m] });
    } else {
      out.push({ kind: m.role === "system" ? "system" : "user", key: m.id, message: m });
    }
  }
  return out;
}

function blockKey(m: Message, i: number, b: Block): string {
  return b.kind === "tool" && b.tool?.id ? `tool:${b.tool.id}` : `${m.id}:${i}`;
}

// What may sit between two tool calls without breaking the run.
function quiet(b: Block): boolean {
  return b.kind === "thinking" || (b.kind === "notice" && b.level === "faint");
}

/** A turn's blocks, with runs of two or more tool calls grouped. */
export function segments(messages: Message[]): Segment[] {
  const out: Segment[] = [];
  let run: BlockSegment[] = [];
  const flush = () => {
    // Quiet blocks around a run aren't part of it.
    let end = run.length;
    while (end > 0 && run[end - 1].block.kind !== "tool") end--;
    const tail = run.slice(end);
    let start = 0;
    while (start < end && run[start].block.kind !== "tool") start++;
    out.push(...run.slice(0, start));
    const body = run.slice(start, end);
    const tools = body.filter((s) => s.block.kind === "tool").map((s) => s.block.tool!);
    if (tools.length >= 2) out.push({ kind: "tools", key: `group:${body[0].key}`, items: body, tools });
    else out.push(...body);
    out.push(...tail);
    run = [];
  };
  for (const m of messages) {
    (m.blocks ?? []).forEach((b, i) => {
      if (blank(b)) return;
      const seg: BlockSegment = { kind: "block", key: blockKey(m, i, b), block: b };
      // A plan or a to-do list is what the reader wants to see: never folded.
      const foldable = b.kind === "tool" && b.tool && !b.tool.plan && !b.tool.todos?.length;
      if (foldable || quiet(b)) run.push(seg);
      else {
        flush();
        out.push(seg);
      }
    });
  }
  flush();
  return out;
}

/** The turn's last edit, opened by default so the change is in view. */
export function lastEditKey(segs: Segment[]): string {
  for (let i = segs.length - 1; i >= 0; i--) {
    const s = segs[i];
    const items = s.kind === "tools" ? s.items : [s];
    for (let j = items.length - 1; j >= 0; j--) if (items[j].block.tool?.diff) return items[j].key;
  }
  return "";
}

export function turnStats(messages: Message[]): MessageStats {
  const t: MessageStats = {};
  for (const m of messages) {
    const s = m.stats;
    if (!s) continue;
    if (s.durationMs) t.durationMs = (t.durationMs ?? 0) + s.durationMs;
    if (s.outputTokens) t.outputTokens = (t.outputTokens ?? 0) + s.outputTokens;
    if (s.cost) t.cost = (t.cost ?? 0) + s.cost;
  }
  return t;
}

export function formatTokens(n: number): string {
  if (n < 1000) return `${n}`;
  if (n < 1_000_000) return `${n < 10_000 ? (n / 1000).toFixed(1).replace(/\.0$/, "") : Math.round(n / 1000)}k`;
  return `${(n / 1_000_000).toFixed(1).replace(/\.0$/, "")}M`;
}

/** "2m 14s · 38k tokens · $0.12", or "" when nothing is known. elapsed
 *  formats the duration (activity.ts's formatElapsed; passed in so this
 *  file has no runtime imports and runs under node's tests as is). */
export function formatStats(s: MessageStats, elapsed: (ms: number) => string): string {
  const parts: string[] = [];
  if (s.durationMs) parts.push(elapsed(s.durationMs));
  if (s.outputTokens) parts.push(`${formatTokens(s.outputTokens)} tokens`);
  if (s.cost && s.cost >= 0.005) parts.push(`$${s.cost.toFixed(2)}`);
  return parts.join(" · ");
}

/** The turn's prose, for copying the whole reply. */
export function turnText(messages: Message[]): string {
  return messages
    .flatMap((m) => m.blocks ?? [])
    .filter((b) => b.kind === "text" && b.text?.trim())
    .map((b) => b.text!.trim())
    .join("\n\n");
}

/** "Ran 3 tools" while done, "Running 3 tools" while one is still going. */
export function groupTitle(tools: ToolBlock[]): string {
  const running = tools.some((t) => t.status === "running");
  return `${running ? "Running" : "Ran"} ${tools.length} tools`;
}
