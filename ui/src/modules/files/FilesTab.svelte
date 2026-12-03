<script lang="ts">
  // The Folder panel's Files tab: the tree of the active session's project
  // folder. Folders are read one at a time, when they are opened, and read
  // again every few seconds while the tab shows — the agent in the tab is
  // changing these files and nothing tells moa when it does.
  import Icon from "../../core/ui/Icon.svelte";
  import Dialog from "../../core/ui/Dialog.svelte";
  import type { MenuItem } from "../../core/ui/menu";
  import { handBack } from "../chatbar/handback.svelte";
  import type { Session } from "../../core/types";
  import { statFile } from "./api";
  import FileRow from "./FileRow.svelte";
  import { change, folderOf, folderFor, message, openFile, openFolder, refresh, rows, toggleFolder, type Row } from "./store.svelte";

  let { session }: { session: Session } = $props();

  const id = $derived(session.id);
  const f = $derived(folderOf(id));
  const all = $derived(rows(f));
  let filter = $state("");
  const shown = $derived(filter.trim() ? all.filter((r) => r.path.toLowerCase().includes(filter.trim().toLowerCase())) : all);

  // An inline row at the top of a folder, for a name being typed.
  let naming = $state<{ kind: "newFile" | "newFolder" | "rename"; path: string; value: string } | null>(null);
  let removing = $state<{ row: Row; files: number; folders: number; partial: boolean } | null>(null);

  // The tree opens on the project folder and keeps up while it shows. 4 s
  // is the Browser pane's port poll twice over: often enough to feel live,
  // seldom enough to cost nothing.
  $effect(() => {
    const sid = id;
    openFolder(sid, "");
    const t = setInterval(() => void refresh(sid), 4000);
    return () => clearInterval(t);
  });

  function pick(row: Row) {
    if (row.dir) toggleFolder(id, row.path);
    else void openFile(id, row.path);
  }

  // Where a new entry goes: into the folder picked, or beside the file.
  function parentOf(row: Row | null): string {
    if (!row) return "";
    if (row.dir) return row.path;
    const i = row.path.lastIndexOf("/");
    return i < 0 ? "" : row.path.slice(0, i);
  }

  function startNew(kind: "newFile" | "newFolder", row: Row | null) {
    const dir = parentOf(row);
    if (dir) openFolder(id, dir);
    naming = { kind, path: dir, value: "" };
  }

  async function commitName() {
    const n = naming;
    if (!n) return;
    naming = null;
    const name = n.value.trim();
    if (!name) return;
    try {
      const to = await change(id, n.kind, n.path, name);
      if (n.kind !== "newFolder" && to) void openFile(id, to);
    } catch (e) {
      folderFor(id).error = message(e);
    }
  }

  async function ask(row: Row) {
    try {
      const s = await statFile(id, row.path);
      removing = { row, files: s.files ?? 0, folders: s.folders ?? 0, partial: !!s.partial };
    } catch (e) {
      folderFor(id).error = message(e);
    }
  }

  async function remove() {
    const r = removing;
    removing = null;
    if (!r) return;
    try {
      await change(id, "delete", r.row.path);
    } catch (e) {
      folderFor(id).error = message(e);
    }
  }

  async function act(kind: "duplicate", row: Row) {
    try {
      await change(id, kind, row.path);
    } catch (e) {
      folderFor(id).error = message(e);
    }
  }

  function items(row: Row): MenuItem[] {
    return [
      { label: "New file…", icon: "file-plus", onselect: () => startNew("newFile", row) },
      { label: "New folder…", icon: "folder-plus", onselect: () => startNew("newFolder", row) },
      { separator: true, label: "" },
      { label: "Rename…", icon: "pencil", onselect: () => (naming = { kind: "rename", path: row.path, value: row.name }) },
      { label: "Duplicate", icon: "copy", onselect: () => void act("duplicate", row) },
      { label: "Mention in the chat bar", icon: "message", onselect: () => handBack(id, `@${row.path} `) },
      { separator: true, label: "" },
      { label: "Delete…", icon: "trash", danger: true, onselect: () => void ask(row) },
    ];
  }

</script>

<div class="head">
  <button class="ghost ic" title="New file" aria-label="New file" onclick={() => startNew("newFile", null)}><Icon name="file-plus" size={15} /></button>
  <button class="ghost ic" title="New folder" aria-label="New folder" onclick={() => startNew("newFolder", null)}><Icon name="folder-plus" size={15} /></button>
  <button class="ghost ic" title="Refresh" aria-label="Refresh" onclick={() => void refresh(id)}><Icon name="refresh" size={15} /></button>
  <label class="find">
    <Icon name="search" size={13} />
    <input bind:value={filter} placeholder="Filter" aria-label="Filter files" spellcheck="false" />
  </label>
</div>

{#if f.error}<div class="err">{f.error}</div>{/if}

<div class="tree">
  {#if naming && naming.path === "" && naming.kind !== "rename"}
    <div class="naming">
      <Icon name={naming.kind === "newFolder" ? "folder" : "file"} size={14} />
      <!-- svelte-ignore a11y_autofocus -->
      <input bind:value={naming.value} autofocus aria-label="Name" spellcheck="false"
        onblur={() => void commitName()}
        onkeydown={(e) => { if (e.key === "Enter") void commitName(); if (e.key === "Escape") naming = null; }} />
    </div>
  {/if}
  {#each shown as row (row.path)}
    {#if naming?.kind === "rename" && naming.path === row.path}
      <div class="naming" style="padding-left: {6 + row.depth * 13}px">
        <Icon name={row.dir ? "folder" : "file"} size={14} />
        <!-- svelte-ignore a11y_autofocus -->
        <input bind:value={naming.value} autofocus aria-label="New name" spellcheck="false"
          onblur={() => void commitName()}
          onkeydown={(e) => { if (e.key === "Enter") void commitName(); if (e.key === "Escape") naming = null; }} />
      </div>
    {:else}
      <FileRow {row} selected={f.selected === row.path} actions={items(row)} onpick={pick} />
      {#if naming && naming.kind !== "rename" && naming.path === row.path && row.dir}
        <div class="naming" style="padding-left: {19 + row.depth * 13}px">
          <Icon name={naming.kind === "newFolder" ? "folder" : "file"} size={14} />
          <!-- svelte-ignore a11y_autofocus -->
          <input bind:value={naming.value} autofocus aria-label="Name" spellcheck="false"
            onblur={() => void commitName()}
            onkeydown={(e) => { if (e.key === "Enter") void commitName(); if (e.key === "Escape") naming = null; }} />
        </div>
      {/if}
    {/if}
  {/each}
  {#if f.truncated[""]}
    <div class="faint note">This folder holds more entries than the panel shows.</div>
  {/if}
</div>

{#if removing}
  {@const r = removing}
  <Dialog title={`Delete ${r.row.name}?`} onclose={() => (removing = null)}>
    {#if r.row.dir}
      The folder and everything in it{#if r.files || r.folders}
        — {r.partial ? "more than " : ""}{r.files} {r.files === 1 ? "file" : "files"}{#if r.folders}, {r.folders} {r.folders === 1 ? "folder" : "folders"}{/if}
      {/if} are removed from <code>{r.row.path}</code>.
    {:else}
      <code>{r.row.path}</code> is removed.
    {/if}
    This cannot be undone from moa.
    {#snippet actions()}
      <button onclick={() => (removing = null)}>Cancel</button>
      <button class="danger" onclick={() => void remove()}>Delete</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .head { display: flex; align-items: center; gap: 2px; padding: 0 2px 6px; }
  .find { flex: 1; min-width: 0; display: flex; align-items: center; gap: 6px; padding: 3px 8px; margin-left: 4px; background: var(--input-bg); border: 1px solid var(--border); border-radius: 8px; color: var(--text-3); }
  .find input { flex: 1; min-width: 0; border: 0; outline: none; background: transparent; color: var(--text); padding: 0; font-size: 12.5px; }
  .tree { flex: 1; min-height: 0; overflow: auto; display: flex; flex-direction: column; gap: 1px; }
  .naming { display: flex; align-items: center; gap: 6px; padding: 2px 6px; color: var(--text-3); }
  .naming input { flex: 1; min-width: 0; padding: 1px 5px; font-size: 12.5px; background: var(--input-bg); border: 1px solid var(--accent); border-radius: 6px; color: var(--text); outline: none; }
  .err { font-size: 12px; color: var(--danger); padding: 2px 6px 6px; }
  .note { font-size: 11.5px; padding: 6px; }
</style>
