// Files attached in each tab's chat bar, kept per session: the chat bar is
// re-created whenever its tab is shown, and the attachments must survive
// that. Each file is stored by the daemon right away (attachments.put);
// sending a message takes the stored paths.
import { rpc } from "../../core/rpc";
import type { AttachmentReply } from "../../core/types";
import { onSessionRemoved } from "../tabs/store.svelte";
import { MAX_UPLOAD_BYTES, attachmentName, base64, formatSize } from "./attach";

/** An element picked in the Browser, for the chip's detail popup. */
export interface PickedElement {
  label: string; // its opening tag, as `<div class="x">`
  url: string;
  selector: string;
  text: string;
  attributes: Record<string, string>;
  styles: [string, string][];
  html: string;
  siblings: string;
}

export interface Attachment {
  id: number;
  name: string;
  state: "uploading" | "done" | "error";
  thumb?: string; // object URL of an image, revoked when the chip goes
  path?: string;
  error?: string;
  // An element picked in the Browser is one chip for two files: its
  // details (selector, HTML, styles) and its picture.
  kind?: "element";
  paths?: string[];
  element?: PickedElement;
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

// Assigned, then read back: `lists[id] ??= []` hands back the plain array,
// not the state proxy, and the first file attached in a tab never showed.
function listFor(sessionId: string): Attachment[] {
  if (!lists[sessionId]) lists[sessionId] = [];
  return lists[sessionId];
}

export function attachmentsFor(sessionId: string): Attachment[] {
  hook();
  return lists[sessionId] ?? [];
}

export function addFiles(sessionId: string, files: File[], pasted: boolean) {
  hook();
  const now = new Date();
  for (const file of files) {
    const list = listFor(sessionId);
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
  return (lists[sessionId] ?? []).filter((a) => a.state === "done" && a.path).flatMap((a) => a.paths ?? [a.path!]);
}

/** An element picked in the Browser, as Claude Code shows one: a chip in
 *  the chat bar, its details and picture sent as files the agent reads, not
 *  pasted into the message. */
export function addElement(sessionId: string, element: PickedElement, details: string, picture?: File) {
  hook();
  const list = listFor(sessionId);
  list.push({ id: ++nextId, name: element.label, state: "uploading", kind: "element", element, thumb: picture ? URL.createObjectURL(picture) : undefined });
  const a = list[list.length - 1];
  void (async () => {
    try {
      const stamp = Date.now().toString(36);
      const put = async (name: string, bytes: Uint8Array) =>
        (await rpc.call<AttachmentReply>("attachments.put", { sessionId, name, data: base64(bytes) })).path;
      const paths = [await put(`element-${stamp}.md`, new TextEncoder().encode(details))];
      if (picture) paths.push(await put(`element-${stamp}.png`, new Uint8Array(await picture.arrayBuffer())));
      a.paths = paths;
      a.path = paths[0];
      a.state = "done";
    } catch (e) {
      a.error = e instanceof Error ? e.message : String(e);
      a.state = "error";
    }
  })();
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
