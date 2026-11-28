// Files attached in each tab's chat bar, kept per session: the chat bar is
// re-created whenever its tab is shown, and the attachments must survive
// that. Each file is stored by the daemon right away (attachments.put);
// sending a message takes the stored paths.
import { rpc } from "../../core/rpc";
import type { AttachmentReply } from "../../core/types";
import { onSessionRemoved } from "../tabs/store.svelte";
import { MAX_UPLOAD_BYTES, attachmentName, base64, formatSize } from "./attach";

export interface Attachment {
  id: number;
  name: string;
  state: "uploading" | "done" | "error";
  thumb?: string; // object URL of an image, revoked when the chip goes
  path?: string;
  error?: string;
}

const lists: Record<string, Attachment[]> = $state({});
let nextId = 0;
let hooked = false;

function hook() {
  if (hooked) return;
  hooked = true;
  onSessionRemoved((id) => {
    for (const a of lists[id] ?? []) release(a);
    delete lists[id];
  });
}

function release(a: Attachment) {
  if (a.thumb) URL.revokeObjectURL(a.thumb);
}

export function attachmentsFor(sessionId: string): Attachment[] {
  hook();
  return lists[sessionId] ?? [];
}

export function addFiles(sessionId: string, files: File[], pasted: boolean) {
  hook();
  const now = new Date();
  for (const file of files) {
    const list = (lists[sessionId] ??= []);
    list.push({
      id: ++nextId,
      name: attachmentName(file, pasted, now),
      state: "uploading",
      thumb: file.type.startsWith("image/") ? URL.createObjectURL(file) : undefined,
    });
    void upload(sessionId, list[list.length - 1], file);
  }
}

async function upload(sessionId: string, a: Attachment, file: File) {
  try {
    if (file.size > MAX_UPLOAD_BYTES) throw new Error(`Too large (${formatSize(file.size)}; the limit is ${formatSize(MAX_UPLOAD_BYTES)})`);
    const data = base64(new Uint8Array(await file.arrayBuffer()));
    const r = await rpc.call<AttachmentReply>("attachments.put", { sessionId, name: a.name, data });
    a.path = r.path;
    a.state = "done";
  } catch (e) {
    a.error = e instanceof Error ? e.message : String(e);
    a.state = "error";
  }
}

export function removeAttachment(sessionId: string, id: number) {
  const list = lists[sessionId];
  const i = list?.findIndex((a) => a.id === id) ?? -1;
  if (i < 0) return;
  release(list[i]);
  list.splice(i, 1);
}

export function donePaths(sessionId: string): string[] {
  return (lists[sessionId] ?? []).filter((a) => a.state === "done" && a.path).map((a) => a.path!);
}

export function isUploading(sessionId: string): boolean {
  return (lists[sessionId] ?? []).some((a) => a.state === "uploading");
}

// takeDone returns the stored paths and drops their chips; uploads still
// running and failed ones stay.
export function takeDone(sessionId: string): string[] {
  const list = lists[sessionId];
  if (!list) return [];
  const paths = donePaths(sessionId);
  for (const a of list) if (a.state === "done") release(a);
  lists[sessionId] = list.filter((a) => a.state !== "done");
  return paths;
}
