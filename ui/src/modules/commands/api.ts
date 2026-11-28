// Daemon calls for the composer menu. Commands change rarely, so they are
// kept for a while per session; files are asked for per query (the daemon
// caches the folder listing).
import { rpc } from "../../core/rpc";
import type { CommandOption, FileEntry } from "../../core/types";

const keepCommands = 30_000;
const commands = new Map<string, { at: number; list: Promise<CommandOption[]> }>();

export function listCommands(sessionId: string): Promise<CommandOption[]> {
  const c = commands.get(sessionId);
  if (c && Date.now() - c.at < keepCommands) return c.list;
  const list = rpc.call<CommandOption[]>("commands.list", { sessionId }).then(
    (l) => l ?? [],
    (e) => {
      commands.delete(sessionId);
      throw e;
    },
  );
  commands.set(sessionId, { at: Date.now(), list });
  return list;
}

export async function listFiles(sessionId: string, query: string, limit = 50): Promise<FileEntry[]> {
  return (await rpc.call<FileEntry[]>("files.list", { sessionId, query, limit })) ?? [];
}
