<script lang="ts">
  // The attach button in the chat bar, plus the chips of attached files.
  // ChatBar also hands it paste and drop events; they return true when they
  // took the event (an image or file). Files are stored by the daemon under
  // ~/.moa and the message gets their paths (see take()).
  import Icon from "../../core/ui/Icon.svelte";
  import type { Session } from "../../core/types";
  import { transferFiles, withAttachments } from "./attach";
  import { addFiles, attachmentsFor, donePaths, isUploading, removeAttachment, takeDone } from "./store.svelte";

  // `text` is bound by ChatBar; the paths are added at send time instead.
  let { session, text = $bindable() }: { session: Session; text: string } = $props();
  void text;

  let input = $state<HTMLInputElement>();
  let root = $state<HTMLElement>();
  const items = $derived(attachmentsFor(session.id));
  const off = $derived(session.state !== "running");

  export function paste(e: ClipboardEvent): boolean {
    if (off) return false;
    const files = transferFiles(e.clipboardData, true);
    if (!files.length) return false;
    addFiles(session.id, files, true);
    return true;
  }

  export function drop(e: DragEvent): boolean {
    if (off) return false;
    const files = transferFiles(e.dataTransfer, false);
    if (!files.length) return false;
    addFiles(session.id, files, false);
    return true;
  }

  // The stored paths, without removing them (to build the message).
  export function paths(): string[] {
    return donePaths(session.id);
  }

  // Returns the stored paths and clears their chips (after a send).
  export function take(): string[] {
    return takeDone(session.id);
  }

  // The message text with one path per line after it.
  export function compose(message: string, files: string[]): string {
    return withAttachments(message, files);
  }

  export function uploading(): boolean {
    return isUploading(session.id);
  }

  function picked() {
    if (!input?.files?.length) return;
    addFiles(session.id, Array.from(input.files), false);
    input.value = ""; // picking the same file again must fire change
  }

  // The whole chat box accepts dropped files. Without accepting dragover
  // the drop never fires, and the Wails runtime's document-level handler
  // (file drops are off for the window) would show a "no drop" cursor, so
  // a file drag stops here.
  $effect(() => {
    const box = root?.closest(".box");
    if (!box) return;
    const over = (e: Event) => {
      const d = (e as DragEvent).dataTransfer;
      if (off || !d?.types.includes("Files")) return;
      e.preventDefault();
      e.stopPropagation();
      d.dropEffect = "copy";
    };
    // A drop on the textarea is handled by ChatBar (and default-prevented
    // there); this catches the rest of the box.
    const dropped = (e: Event) => {
      if (e.defaultPrevented || !(e as DragEvent).dataTransfer?.types.includes("Files")) return;
      e.preventDefault();
      e.stopPropagation();
      drop(e as DragEvent);
    };
    box.addEventListener("dragenter", over);
    box.addEventListener("dragover", over);
    box.addEventListener("drop", dropped);
    return () => {
      box.removeEventListener("dragenter", over);
      box.removeEventListener("dragover", over);
      box.removeEventListener("drop", dropped);
    };
  });
</script>

<span class="attach" bind:this={root}>
  <button class="ghost clip" title="Attach files (you can also paste or drop them)" disabled={off} onclick={() => input?.click()}>
    <Icon name="paperclip" size={15} />
  </button>
  <input bind:this={input} type="file" multiple hidden onchange={picked} />
  {#each items as a (a.id)}
    <span class="chip" class:bad={a.state === "error"} title={a.error ? `${a.name}: ${a.error}` : (a.path ?? `${a.name} (uploading)`)}>
      {#if a.state === "uploading"}
        <Icon name="loader" size={12} spin />
      {:else if a.state === "error"}
        <Icon name="alert" size={12} />
      {:else if a.thumb}
        <img src={a.thumb} alt="" />
      {:else}
        <Icon name="file" size={12} />
      {/if}
      <span class="name">{a.name}</span>
      <button class="ghost x" title="Remove" onclick={() => removeAttachment(session.id, a.id)}><Icon name="x" size={11} /></button>
    </span>
  {/each}
</span>

<style>
  .attach { display: flex; align-items: center; gap: 4px; min-width: 0; flex-wrap: wrap; }
  .clip { display: flex; align-items: center; padding: 3px 5px; color: var(--text-2); border-radius: 6px; }
  .clip:hover:not(:disabled) { color: var(--text); background: var(--bg-2); }
  .chip {
    display: flex; align-items: center; gap: 4px; max-width: 180px; height: 22px; padding: 0 2px 0 5px;
    font-size: 11.5px; color: var(--text-2); background: var(--bg-2); border: 1px solid var(--border); border-radius: 6px;
  }
  .chip.bad { color: var(--danger); border-color: var(--danger); background: var(--danger-bg); }
  .chip img { width: 16px; height: 16px; object-fit: cover; border-radius: 3px; flex: none; }
  .name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .x { display: flex; padding: 2px; border-radius: 4px; color: inherit; flex: none; }
  .x:hover { background: var(--bg-3); }
</style>
