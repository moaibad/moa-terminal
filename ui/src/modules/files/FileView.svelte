<script lang="ts">
  // A file of the session's project folder, open in the work area beside
  // Chat and Terminal rather than in the sidebar: a tree panel is 300 px
  // wide and reading code in it is miserable.
  //
  // The agent in the tab edits the same file. So the panel re-reads it
  // while it shows: untouched, the text is taken straight in; half-typed,
  // the file is marked stale and the user chooses, and a save onto a file
  // that moved on is refused by the daemon rather than silently winning.
  import { untrack } from "svelte";
  import { EditorView } from "@codemirror/view";
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import { editable, extensions, language, languageFor } from "./editor";
  import { languageOf } from "./language";
  import { folderFor, folderOf, reloadFile, saveFile } from "./store.svelte";

  let { sessionId, visible }: { sessionId: string; visible: boolean } = $props();

  const f = $derived(folderOf(sessionId));
  const file = $derived(f.file);
  const dirty = $derived(!!file && file.text !== file.saved);

  let host = $state<HTMLDivElement>();
  let view = $state<EditorView | null>(null);

  // One editor per file opened. Switching files makes a new one rather
  // than reusing it: the text, the language, the history and the folds
  // all belong to that file, and none of them should carry over.
  $effect(() => {
    const el = host;
    const path = file?.path;
    if (!el || !path) return;
    const v = new EditorView({
      doc: untrack(() => folderOf(sessionId).file?.text ?? ""),
      parent: el,
      extensions: extensions(
        (text) => {
          // The file may have been closed or swapped while this editor
          // was still on screen for a frame.
          const open = folderFor(sessionId).file;
          if (open?.path === path) open.text = text;
        },
        () => void saveFile(sessionId),
      ),
    });
    view = v;
    // The parser is a chunk of its own, so the file shows at once and
    // gains its colour a tick later.
    void languageFor(languageOf(path)).then((ext) => {
      if (!v.dom.isConnected) return;
      v.dispatch({ effects: language.reconfigure(ext) });
    });
    return () => {
      v.destroy();
      if (view === v) view = null;
    };
  });

  // Text that arrived from the daemon rather than from typing: the first
  // read, a reload, or the agent's own edit taken in while nothing was
  // typed. Comparing first is what stops this echoing every keystroke.
  $effect(() => {
    const text = file?.text ?? "";
    const v = view;
    if (!v || v.state.doc.toString() === text) return;
    v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: text } });
  });

  // A file read past the daemon's limit is shown but cannot be saved, so
  // it is not offered as editable either.
  $effect(() => {
    const ro = !!file?.truncated;
    view?.dispatch({ effects: editable.reconfigure(EditorView.editable.of(!ro)) });
  });

  // CodeMirror measures nothing while it is display:none, so it is told
  // to look again when the view comes back.
  $effect(() => {
    if (visible) view?.requestMeasure();
  });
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
      <div class="editor" bind:this={host}></div>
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
  .editor { flex: 1; min-height: 0; overflow: hidden; }
</style>
