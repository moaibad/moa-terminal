<script lang="ts">
  // A file of the session's project folder, open in the work area beside
  // Chat and Terminal rather than in the sidebar: a tree panel is 300 px
  // wide and reading code in it is miserable.
  //
  // The agent in the tab edits the same file. So the panel re-reads it
  // while it shows: untouched, the text is taken straight in; half-typed,
  // the file is marked stale and the user chooses, and a save onto a file
  // that moved on is refused by the daemon rather than silently winning.
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import { folderOf, reloadFile, saveFile } from "./store.svelte";

  let { sessionId, visible }: { sessionId: string; visible: boolean } = $props();

  const f = $derived(folderOf(sessionId));
  const file = $derived(f.file);
  const dirty = $derived(!!file && file.text !== file.saved);
  const lines = $derived(file ? Math.max(1, file.text.split("\n").length) : 1);

  let box = $state<HTMLTextAreaElement>();
  let gutter = $state<HTMLDivElement>();

  // The numbers scroll with the text rather than being drawn into it, so
  // the box stays a plain textarea the browser handles.
  function onscroll() {
    if (gutter && box) gutter.scrollTop = box.scrollTop;
  }

  function onkeydown(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "s") {
      e.preventDefault();
      void saveFile(sessionId);
    }
  }
</script>

<div class="file" class:hidden={!visible}>
  {#if file}
    <div class="bar">
      <Icon name="file" size={15} />
      <span class="path" title={file.path}>{file.path}</span>
      {#if dirty}<span class="dot" title="Not saved">●</span>{/if}
      <span class="grow"></span>
      {#if file.busy}<Spinner size={14} />{/if}
      {#if file.stale}
        <span class="stale"><Icon name="alert" size={13} /> Changed on disk</span>
        <button onclick={() => void reloadFile(sessionId)}>Reload</button>
        <button onclick={() => void saveFile(sessionId, true)}>Overwrite</button>
      {:else}
        <button class="primary" disabled={!dirty || file.busy || file.binary || file.truncated} onclick={() => void saveFile(sessionId)}>
          <Icon name="save" size={13} /> Save
        </button>
      {/if}
    </div>
    {#if file.error}<div class="err">{file.error}</div>{/if}
    {#if file.binary}
      <div class="note faint">This file is not text, so moa does not show it.</div>
    {:else}
      {#if file.truncated}
        <div class="warn">Only the first part of this file is shown, so it cannot be saved from here.</div>
      {/if}
      <div class="editor">
        <div class="gutter" bind:this={gutter} aria-hidden="true">
          {#each { length: lines } as _, i (i)}<div>{i + 1}</div>{/each}
        </div>
        <textarea
          bind:this={box}
          bind:value={file.text}
          readonly={file.truncated}
          spellcheck="false"
          aria-label={file.path}
          {onscroll}
          {onkeydown}
        ></textarea>
      </div>
    {/if}
  {/if}
</div>

<style>
  .file { position: absolute; inset: 0; display: flex; flex-direction: column; min-height: 0; }
  .hidden { display: none; }
  .bar { display: flex; align-items: center; gap: 8px; padding: 8px 12px; border-bottom: 1px solid var(--border); }
  .path { font-family: var(--mono, monospace); font-size: 12.5px; color: var(--text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .dot { color: var(--warning); font-size: 10px; }
  .grow { flex: 1; }
  .stale { display: flex; align-items: center; gap: 5px; font-size: 12px; color: var(--warning); }
  .err { font-size: 12px; color: var(--danger); padding: 6px 12px; }
  .warn { font-size: 12px; color: var(--warning); padding: 6px 12px; }
  .note { padding: 24px; text-align: center; font-size: 13px; }
  .editor { flex: 1; min-height: 0; display: flex; overflow: hidden; }
  .gutter {
    flex: none; overflow: hidden; padding: 10px 8px 10px 12px; text-align: right;
    font-family: var(--mono, monospace); font-size: 12px; line-height: 1.6; color: var(--text-3);
    user-select: none; border-right: 1px solid var(--border);
  }
  textarea {
    flex: 1; min-width: 0; resize: none; border: 0; outline: none; background: transparent; color: var(--text);
    padding: 10px 14px; font-family: var(--mono, monospace); font-size: 12px; line-height: 1.6; tab-size: 4;
  }
</style>
