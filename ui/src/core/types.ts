// Mirrors proto/*.go. Additive only, like the Go side.

export interface Project { id: string; name: string; path: string; dir: string; missing: boolean; scratch?: boolean }
export interface ProfileCapabilities { history: boolean; historyDelete?: boolean; historyRename?: boolean; usage: boolean; transcript: boolean; prompts: boolean; models?: boolean; permissions?: boolean; commands?: boolean; transcriptBeta?: boolean }
export interface Profile {
  id: string; name: string; provider: string; skipPermissions: boolean; capabilities: ProfileCapabilities;
  /** Default first, the one skipPermissions uses last. */
  permissions?: PermissionOption[];
}
export interface ConfigSnapshot {
  projects: Project[];
  profiles: Profile[];
  ui: { defaultView: "chat" | "terminal" };
  terminal: { fontFamily: string; fontSize: number; scrollback: number };
  errors: string[];
  paths: { root: string; config: string };
}
export interface UIState { sidebarCollapsed: boolean; lastProfileId: string; theme?: string }

export type SessionMode = "new" | "continue" | "resume";
export interface Session {
  id: string; projectId: string; profileId: string; provider: string; title: string; name?: string;
  mode: SessionMode; agentSessionId: string; state: "running" | "exited"; exitCode: number;
  error?: string; createdAt: string;
  model?: string; effort?: string; modelName?: string; permission?: string;
}
export interface SessionCreateReply { session: Session; alreadyOpen: boolean }

export interface ModelOption { id: string; name: string; efforts?: string[] }
export interface PermissionOption { id: string; name: string; note?: string; bypass?: boolean }
export interface ModelsReply {
  profileId: string; models: ModelOption[]; efforts: string[]; resumeKeepsModel?: boolean; switchesInPlace?: boolean;
  perModelEfforts?: boolean; permissions?: PermissionOption[];
}
export interface CommandOption { name: string; description?: string; source?: string }
export interface FileEntry { path: string; dir?: boolean }
export interface AttachmentReply { path: string }

export interface HistoryEntry { id: string; title: string; updatedAt: string }

export interface UsageWindow { group: string; name: string; pct: number; kind: "used" | "remaining"; resetsAt?: string; disabled?: boolean }
export interface ProfileUsage { profileId: string; windows: UsageWindow[]; updatedAt: string; error?: string }

/** Lines start with " " (context), "-" or "+". A start of 0: line numbers unknown. */
export interface DiffHunk { oldStart: number; newStart: number; lines: string[] }
export interface Diff { file: string; old: string; new: string; hunks?: DiffHunk[]; truncated?: boolean }
export interface TodoItem { text: string; status: "pending" | "in_progress" | "completed" | string }
/** Fetched on demand with "transcript.image". */
export interface ImageRef { id: string; mime?: string; size?: number }
export interface TranscriptImage { mime: string; data: string }
export interface ToolBlock {
  id: string; name: string; title: string; input?: string; output?: string; status: "running" | "done" | "error"; diff?: Diff;
  /** The path, command or pattern the call is about, without a verb. */
  detail?: string;
  /** Quiet words after the detail: a Bash call's description. */
  note?: string;
  /** "markdown": output is prose to render. */
  format?: string;
  plan?: string; todos?: TodoItem[]; images?: ImageRef[];
}
export interface Block {
  kind: "text" | "thinking" | "tool" | "notice" | "image" | "todos" | "shell";
  text?: string; tool?: ToolBlock;
  /** A notice's collapsible body; a shell command's output. */
  detail?: string;
  level?: "info" | "faint" | "error";
  image?: ImageRef; todos?: TodoItem[];
}
export interface MessageStats { durationMs?: number; inputTokens?: number; outputTokens?: number; cost?: number }
export interface Message { id: string; role: "user" | "assistant" | "system"; time?: string; blocks: Block[]; stats?: MessageStats }
export interface TranscriptUpdate { sessionId: string; reset: boolean; upserts: Message[]; ready: boolean; busy: boolean }

export interface PromptOption { id: string; label: string; hint?: string }
export interface Prompt { id: string; sessionId: string; kind: "question" | "permission" | "plan" | "generic"; title: string; body?: string; options: PromptOption[]; allowText: boolean; questions?: PromptQuestion[] }
/** One question of a form (Prompt.questions): answered whole, per question the labels picked and any typed answer. */
export interface PromptQuestion { header?: string; title: string; options: PromptOption[]; multiple?: boolean; allowText: boolean }
export interface PromptsUpdate { sessionId: string; prompts: Prompt[]; needsInput: boolean }
