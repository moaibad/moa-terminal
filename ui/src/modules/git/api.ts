// The daemon's git module. Every call that changes something answers with
// the state afterwards and with whatever git printed, so a refusal reaches
// the user in git's own words rather than moa's paraphrase.
import { rpc } from "../../core/rpc";

export interface GitChange {
  path: string;
  orig?: string;
  status: string; // M A D R C T ? U
  staged?: boolean;
  unstaged?: boolean;
}

export interface GitState {
  repo: boolean;
  branch?: string;
  detached?: boolean;
  upstream?: string;
  ahead?: number;
  behind?: number;
  conflicts?: number;
  changes: GitChange[];
  truncated?: boolean;
}

export interface GitBranch {
  name: string;
  current?: boolean;
  remote?: boolean;
  head?: string;
}

export interface GitBranches {
  current?: string;
  detached?: boolean;
  branches: GitBranch[];
}

export interface GitCommit {
  sha: string;
  subject: string;
  author?: string;
  when?: string;
}

export interface GitDone {
  state: GitState;
  output?: string;
}

export const state = (sessionId: string) => rpc.call<GitState>("git.state", { sessionId });
export const branches = (sessionId: string) => rpc.call<GitBranches>("git.branches", { sessionId });
export const log = (sessionId: string, limit = 20) => rpc.call<GitCommit[]>("git.log", { sessionId, limit });

export const stage = (sessionId: string, paths: string[], on: boolean) =>
  rpc.call<GitDone>("git.stage", { sessionId, paths, stage: on });
export const discard = (sessionId: string, paths: string[]) => rpc.call<GitDone>("git.discard", { sessionId, paths });
export const commit = (sessionId: string, message: string, push = false) =>
  rpc.call<GitDone>("git.commit", { sessionId, message, push });
export const fetch = (sessionId: string) => rpc.call<GitDone>("git.fetch", { sessionId });
export const pull = (sessionId: string) => rpc.call<GitDone>("git.pull", { sessionId });
export const push = (sessionId: string) => rpc.call<GitDone>("git.push", { sessionId });
export const switchTo = (sessionId: string, branch: string, create = false, from = "") =>
  rpc.call<GitDone>("git.switch", { sessionId, branch, create, from });
