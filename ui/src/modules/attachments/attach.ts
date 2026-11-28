// Attachment helpers for the chat bar (no UI): naming pasted images,
// picking files out of clipboard/drop data, and putting the stored paths
// into the message the agent gets.

// The control socket refuses messages over 16 MiB and drops the
// connection, so a file must stay under that once base64-encoded (4/3 of
// its size) with room for the envelope. The daemon's own limit is higher.
export const MAX_UPLOAD_BYTES = 12_000_000;

const imageExt: Record<string, string> = {
  "image/png": "png",
  "image/jpeg": "jpg",
  "image/gif": "gif",
  "image/webp": "webp",
  "image/bmp": "bmp",
  "image/svg+xml": "svg",
  "image/avif": "avif",
};

function pad(n: number): string {
  return String(n).padStart(2, "0");
}

// pasted-20261128-143005.png: a screenshot pasted from the clipboard has no
// name (or a generic "image.png"), so it gets one from the time.
export function pastedName(type: string, now: Date): string {
  const stamp =
    `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}` +
    `-${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`;
  return `pasted-${stamp}.${imageExt[type] ?? "png"}`;
}

export function attachmentName(file: { name: string; type: string }, pasted: boolean, now: Date): string {
  // Chromium names every clipboard image "image.png".
  if (!file.name || (pasted && /^image\.\w+$/.test(file.name))) return pastedName(file.type, now);
  return file.name;
}

type FileList_ = { readonly length: number; [i: number]: File };
type Items = { readonly length: number; [i: number]: { kind: string; getAsFile(): File | null } };
export type TransferLike = { files?: FileList_ | null; items?: Items | null; getData?(type: string): string };

// The files a paste or drop carries. A paste that also has text (copied
// spreadsheet cells come with a picture of them) stays a text paste.
export function transferFiles(dt: TransferLike | null | undefined, paste: boolean): File[] {
  if (!dt) return [];
  if (paste && dt.getData?.("text/plain")) return [];
  const out: File[] = [];
  if (dt.files?.length) {
    for (let i = 0; i < dt.files.length; i++) out.push(dt.files[i]);
  } else if (dt.items) {
    for (let i = 0; i < dt.items.length; i++) {
      const it = dt.items[i];
      const f = it.kind === "file" ? it.getAsFile() : null;
      if (f) out.push(f);
    }
  }
  return out;
}

// Paths with spaces are quoted so the agent reads them as one path.
export function quotePath(p: string): string {
  return /\s/.test(p) ? `"${p}"` : p;
}

// The message text followed by one attached path per line.
export function withAttachments(text: string, paths: string[]): string {
  return [text.trim(), ...paths.map(quotePath)].filter(Boolean).join("\n");
}

export function base64(bytes: Uint8Array): string {
  let s = "";
  // Chunks keep String.fromCharCode under the argument limit.
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  return btoa(s);
}

export function formatSize(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${Math.round(n / 1024)} KB`;
  return `${(n / 1_000_000).toFixed(1)} MB`;
}
