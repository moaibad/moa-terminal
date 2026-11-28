<script lang="ts">
  import type { ImageRef } from "../../core/types";
  import { imageURL } from "./images";

  let { sessionId, image }: { sessionId: string; image: ImageRef } = $props();
  let src = $state("");
  let failed = $state("");
  let large = $state(false);

  $effect(() => {
    const id = image.id;
    let live = true;
    src = "";
    failed = "";
    imageURL(sessionId, id).then(
      (u) => live && (src = u),
      (e) => live && (failed = e instanceof Error ? e.message : String(e)),
    );
    return () => (live = false);
  });

  const size = $derived(image.size ? `${Math.max(1, Math.round(image.size / 1024))} KB` : "");
</script>

{#if src}
  <button class="img ghost" class:large onclick={() => (large = !large)} title={large ? "Show smaller" : "Show larger"}>
    <img {src} alt="" />
  </button>
{:else}
  <span class="ph faint" title={failed}>{failed ? "[image]" : "Loading image…"}{size ? ` · ${size}` : ""}</span>
{/if}

<style>
  .img { padding: 0; border: 1px solid var(--border); border-radius: var(--radius); overflow: hidden; display: inline-flex; max-width: 100%; background: var(--bg-2); cursor: zoom-in; }
  .img img { display: block; max-width: 240px; max-height: 180px; object-fit: contain; }
  .img.large { cursor: zoom-out; }
  .img.large img { max-width: 100%; max-height: 70vh; }
  .ph { display: inline-block; font-size: 12px; border: 1px dashed var(--border); border-radius: var(--radius); padding: 4px 8px; }
</style>
