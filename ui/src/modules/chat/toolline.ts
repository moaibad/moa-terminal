// How a tool call reads as one quiet line: an icon, the verb for what the
// agent did, the path or command in the code font, and the lines it changed
// at the right. A run of calls sums up in one line ("Read 3 files, searched
// twice"), so a turn with twenty calls stays a column of words instead of a
// stack of cards.
// It keeps no runtime imports, so node's tests run it as is.
import type { Diff, ToolBlock } from "../../core/types";

/** What a call did, for counting a run of them. */
export type ToolKind = "read" | "search" | "list" | "edit" | "run" | "other";

function base(p: string): string {
  const parts = p.split(/[\\/]/);
  return parts[parts.length - 1] || p;
}

/** The command a shell line is about: the first of its steps that isn't a
 *  cd, pwd or echo, past environment assignments. "git grep" counts as its
 *  own program, since it searches rather than touching the repository. */
export function program(line: string): string {
  let first = "";
  for (const part of line.split(/[&;|]+/)) {
    const words = part.trim().split(/\s+/).filter(Boolean);
    while (words.length && /^[A-Za-z_][A-Za-z0-9_]*=/.test(words[0])) words.shift();
    if (!words.length) continue;
    let name = base(words[0]);
    if (name === "git" && words[1] === "grep") name = "git grep";
    if (!first) first = name;
    if (name === "cd" || name === "pwd" || name === "echo") continue;
    return name;
  }
  return first;
}

const READ_PROGRAMS = new Set(["cat", "sed", "head", "tail", "nl", "less", "bat", "wc", "type"]);
const SEARCH_PROGRAMS = new Set(["rg", "grep", "git grep", "find", "fd", "ag", "ack", "Select-String"]);
const LIST_PROGRAMS = new Set(["ls", "tree", "dir", "pwd"]);

function shellKind(cmd: string): ToolKind {
  const p = program(cmd);
  if (READ_PROGRAMS.has(p)) return "read";
  if (SEARCH_PROGRAMS.has(p)) return "search";
  if (LIST_PROGRAMS.has(p)) return "list";
  return "run";
}

function shell(tool: ToolBlock): boolean {
  const n = tool.name;
  return n === "Bash" || n === "PowerShell" || n === "BashOutput" || n === "KillShell" || n === "bash";
}

/** What a call did, so a run of them can be summed up. Web lookups count as
 *  searches: the reader cares that the agent went looking. */
export function toolKind(tool: ToolBlock): ToolKind {
  if (shell(tool)) return shellKind(tool.detail ?? tool.input ?? "");
  switch (tool.name) {
    case "Read":
    case "NotebookRead":
    case "read":
      return "read";
    case "Grep":
    case "Glob":
    case "WebSearch":
    case "WebFetch":
    case "grep":
    case "glob":
    case "webfetch":
      return "search";
    case "LS":
    case "list":
      return "list";
    case "Edit":
    case "MultiEdit":
    case "NotebookEdit":
    case "Write":
    case "edit":
    case "write":
      return "edit";
    default:
      return tool.diff ? "edit" : "other";
  }
}

export interface ToolLook {
  /** A name from Icon.svelte. */
  icon: string;
  /** The verb in its bare form; doneVerb and nowVerb put it in tense. */
  verb: string;
}

/** A call's icon and verb. A shell command is read by what it does, so
 *  `cat x.go` reads "Read" and not "Ran". */
export function toolLook(tool: ToolBlock): ToolLook {
  if (shell(tool)) {
    const cmd = tool.detail ?? tool.input ?? "";
    switch (shellKind(cmd)) {
      case "read":
        return { icon: "file", verb: "Read" };
      case "search":
        return { icon: "search", verb: "Search" };
      case "list":
        return { icon: "folder", verb: "List" };
      default:
        return program(cmd) === "git" ? { icon: "terminal", verb: "Git" } : { icon: "terminal", verb: "Run" };
    }
  }
  switch (tool.name) {
    case "Read":
    case "NotebookRead":
    case "read":
      return { icon: "file", verb: "Read" };
    case "Edit":
    case "MultiEdit":
    case "NotebookEdit":
    case "edit":
      return { icon: "pencil", verb: "Edit" };
    case "Write":
    case "write":
      return { icon: "pencil", verb: "Write" };
    case "Grep":
    case "Glob":
    case "grep":
    case "glob":
      return { icon: "search", verb: "Search" };
    case "LS":
    case "list":
      return { icon: "folder", verb: "List" };
    case "WebFetch":
    case "WebSearch":
    case "webfetch":
      return { icon: "globe", verb: "Web" };
    case "Task":
    case "Agent":
      return { icon: "bot", verb: "Agent" };
    case "TodoWrite":
    case "todowrite":
      return { icon: "list", verb: "Plan" };
    case "ExitPlanMode":
      return { icon: "list", verb: "Plan" };
    case "AskUserQuestion":
      return { icon: "message", verb: "Ask" };
  }
  // An MCP tool is named by its own tool, as its title already reads.
  if (tool.name.startsWith("mcp__")) {
    const parts = tool.name.split("__");
    return { icon: "bot", verb: parts[parts.length - 1] };
  }
  return { icon: "terminal", verb: tool.name };
}

const DONE: Record<string, string> = { Edit: "Edited", Write: "Wrote", Run: "Ran", Git: "Ran", Search: "Searched", List: "Listed", Web: "Looked up", Plan: "Planned", Ask: "Asked", Agent: "Delegated" };
const NOW: Record<string, string> = { Read: "Reading", Edit: "Editing", Write: "Writing", Run: "Running", Git: "Running", Search: "Searching", List: "Listing", Web: "Looking up", Plan: "Planning", Ask: "Asking", Agent: "Delegating" };

/** How a call's line reads once it is done. */
export function doneVerb(verb: string): string {
  return DONE[verb] ?? verb;
}

/** How it reads while it runs. */
export function nowVerb(verb: string): string {
  return NOW[verb] ?? verb;
}

// The titles the providers build, so a provider that sends no detail of its
// own (agy, whose titles come from ACP) still gets a bare path in its row.
const TITLE_PREFIXES = ["Reading ", "Editing ", "Writing ", "Running ", "Searching the web: ", "Finding files ", "Opening ", "Agent: ", "Searching "];

/** The detail hidden in a title the daemon built, or "" when the title says
 *  something else entirely. */
export function detailFromTitle(title: string): string {
  for (const p of TITLE_PREFIXES) {
    if (!title.startsWith(p)) continue;
    const rest = title.slice(p.length).trim();
    // Grep's title quotes its pattern.
    return rest.startsWith('"') && rest.endsWith('"') && rest.length > 1 ? rest.slice(1, -1) : rest;
  }
  return "";
}

export interface ToolDetail {
  /** What the row shows in the code font. */
  text: string;
  /** The folder of a path outside the session's, shown faint after it. */
  dim: string;
}

function pathish(s: string): boolean {
  return !/\s/.test(s) && !s.includes("://") && /[\\/]/.test(s);
}

/** A path as the row shows it: inside the session's folder, relative to it;
 *  outside, its name with its folder faint after it. */
export function shortPath(p: string, dir: string): ToolDetail {
  if (dir) {
    const root = dir.replace(/[\\/]+$/, "");
    for (const sep of ["/", "\\"]) {
      if (p.startsWith(root + sep)) return { text: p.slice(root.length + 1), dim: "" };
    }
  }
  const name = base(p);
  const folder = p.slice(0, p.length - name.length).replace(/[\\/]+$/, "");
  return folder ? { text: name, dim: folder } : { text: p, dim: "" };
}

/** What a call's row shows after its verb. `dir` is the session's folder. */
export function toolDetail(tool: ToolBlock, dir = ""): ToolDetail {
  const raw = (tool.detail ?? "").trim() || detailFromTitle(tool.title ?? "");
  if (!raw) return { text: "", dim: "" };
  return pathish(raw) ? shortPath(raw, dir) : { text: raw, dim: "" };
}

/** What the agent is at now, as one phrase for the activity line: "Editing
 *  ui/foo.ts". A provider that sends no detail of its own (agy, whose
 *  titles come from ACP) keeps the title it built. */
export function nowLabel(tool: ToolBlock, dir = ""): string {
  if (!(tool.detail ?? "").trim()) return (tool.title || tool.name || "Working").trim();
  const d = toolDetail(tool, dir);
  return [nowVerb(toolLook(tool).verb), d.text].filter(Boolean).join(" ");
}

/** The lines a call's change added and removed, for the right of its row.
 *  It counts what DiffView draws (diffrows.ts), so a row and the diff it
 *  opens to never disagree. */
export function toolFigures(tool: ToolBlock): { add: number; del: number } {
  const d: Diff | undefined = tool.diff;
  if (!d) return { add: 0, del: 0 };
  if (d.hunks?.length) {
    let add = 0;
    let del = 0;
    for (const h of d.hunks) {
      for (const l of h.lines ?? []) {
        if (l[0] === "+") add++;
        else if (l[0] === "-") del++;
      }
    }
    return { add, del };
  }
  return { add: (d.new ?? "").split("\n").length, del: d.old ? d.old.split("\n").length : 0 };
}

function lower(s: string): string {
  return s.charAt(0).toLowerCase() + s.slice(1);
}

/** A run of calls in one line: "Read 3 files, searched twice, ran 1
 *  command". */
export function runSummary(tools: ToolBlock[]): string {
  const n: Record<ToolKind, number> = { read: 0, search: 0, list: 0, edit: 0, run: 0, other: 0 };
  for (const t of tools) n[toolKind(t)]++;
  const parts: string[] = [];
  const add = (count: number, one: string, many: string) => {
    if (!count) return;
    const text = (count === 1 ? one : many).replace("%d", String(count));
    parts.push(parts.length ? lower(text) : text);
  };
  add(n.read, "Read 1 file", "Read %d files");
  add(n.search, "Searched once", "Searched %d times");
  add(n.list, "Listed 1 folder", "Listed %d folders");
  add(n.edit, "Edited 1 file", "Edited %d files");
  add(n.run, "Ran 1 command", "Ran %d commands");
  add(n.other, "Used 1 tool", "Used %d tools");
  return parts.join(", ");
}

export interface WorkLine {
  /** "Worked for 2m 14s", or "Worked" when no duration is known. */
  label: string;
  /** "· 4 tools · 2 files edited", or "". */
  note: string;
  /** How many calls failed. */
  failed: number;
}

/** The one line a finished turn's work folds into. `elapsed` formats the
 *  duration (activity.ts's formatElapsed, passed in so this file keeps no
 *  runtime imports and runs under node's tests as is). */
export function workLine(tools: ToolBlock[], durationMs: number | undefined, elapsed: (ms: number) => string): WorkLine {
  const edited = new Set<string>();
  let failed = 0;
  for (const t of tools) {
    if (t.status === "error") failed++;
    const f = toolFigures(t);
    if (f.add + f.del > 0) edited.add(t.diff?.file || t.detail || t.id);
  }
  const parts: string[] = [];
  if (tools.length) parts.push(`${tools.length} ${tools.length === 1 ? "tool" : "tools"}`);
  if (edited.size) parts.push(`${edited.size} ${edited.size === 1 ? "file" : "files"} edited`);
  if (failed) parts.push(`${failed} failed`);
  return {
    label: durationMs ? `Worked for ${elapsed(durationMs)}` : "Worked",
    note: parts.length ? `· ${parts.join(" · ")}` : "",
    failed,
  };
}
