<script lang="ts">
  import { modLabel } from "../../core/platform";
  import Icon from "../../core/ui/Icon.svelte";
  import { activeSession, chatBeta, chatSupported, effectiveView, setView } from "../tabs/store.svelte";
  import { closeFile, folderOf, showFile } from "../files/store.svelte";
  import { boardOf, showBoard } from "../canvas/store.svelte";

  const s = $derived(activeSession());
  // Agents without a chat view only have their terminal: no toggle at all.
  const chatOk = $derived(s ? chatSupported(s) : false);
  // What the tab shows, not what was stored for it.
  const beta = $derived(s ? chatBeta(s) : false);
  // A file opened from the Folder panel joins the toggle while it is open,
  // and the toggle is how it is left again.
  const file = $derived(s ? folderOf(s.id).file : null);
  const board = $derived(s ? boardOf(s.id) : null);
  const view = $derived(board?.showing ? "canvas" : file?.showing ? "file" : s ? effectiveView(s) : "chat");
  const base = $derived(file ? (file.path.split("/").pop() ?? file.path) : "");

  // Leaving whatever had the work area is part of picking another view:
  // the board and an open file both take it, and only one may win.
  function pick(id: string, v: "chat" | "terminal") {
    showFile(id, false);
    showBoard(id, false);
    setView(id, v);
  }
</script>

<!-- A tab whose agent has no chat view still gets the toggle once a file
     is open in it, since the toggle is also how the file is left. -->
{#if s && (chatOk || file)}
  <div class="toggle" role="group" aria-label="View">
    {#if chatOk}
    <button class:on={view === "chat"} title={beta ? `Chat (beta: may lag behind or miss parts of the conversation; the terminal is exact) · ${modLabel}Shift+M` : `Chat (${modLabel}Shift+M)`} onclick={() => pick(s.id, "chat")}>
      <Icon name="message" size={14} /> Chat{#if beta}<span class="beta">beta</span>{/if}
    </button>
    <button class:on={view === "terminal"} title={`Terminal (${modLabel}Shift+M)`} onclick={() => pick(s.id, "terminal")}>
      <Icon name="terminal" size={14} /> Terminal
    </button>
    {/if}
    {#if file}
      <button class:on={view === "file"} title={file.path} onclick={() => { showBoard(s.id, false); showFile(s.id, true); }}>
        <Icon name="file" size={14} /> {base}
      </button>
      <button class="shut" title="Close the file" aria-label="Close the file" onclick={() => closeFile(s.id)}>
        <Icon name="x" size={12} />
      </button>
    {/if}
  </div>
{/if}

<style>
  .toggle { display: flex; border: 1px solid var(--border-strong); border-radius: var(--radius); overflow: hidden; margin: 0 8px; }
  button { border: 0; border-radius: 0; padding: 3px 10px; display: flex; gap: 5px; align-items: center; color: var(--text-2); }
  .beta { font-size: 9px; text-transform: uppercase; letter-spacing: .04em; padding: 0 4px; border-radius: 3px; border: 1px solid var(--border-strong); color: var(--text-3); font-weight: 600; }
  button.on { background: var(--bg-3); color: var(--text); font-weight: 600; }
  button.shut { padding: 3px 6px; color: var(--text-3); }
</style>
