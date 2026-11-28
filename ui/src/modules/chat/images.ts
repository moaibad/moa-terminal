// Images in the conversation are fetched one at a time when shown (see
// proto.ImageRef): transcript snapshots carry only their ids.
import { rpc } from "../../core/rpc";
import type { TranscriptImage } from "../../core/types";
import { Lru } from "./lru";

// Decoded screenshots are large; only the recent ones stay in memory.
const cache = new Lru<string, Promise<string>>(40);

/** A data: URL for one image of a session's conversation. */
export function imageURL(sessionId: string, imageId: string): Promise<string> {
  const key = `${sessionId}\n${imageId}`;
  let p = cache.get(key);
  if (!p) {
    p = rpc.call<TranscriptImage>("transcript.image", { sessionId, imageId }, 20_000).then((r) => {
      if (!/^image\/(png|jpeg|gif|webp)$/.test(r?.mime ?? "")) throw new Error("unsupported image");
      return `data:${r.mime};base64,${r.data}`;
    });
    // A failure isn't kept: the image may load once the daemon has it.
    p.catch(() => cache.delete(key));
    cache.set(key, p);
  }
  return p;
}
