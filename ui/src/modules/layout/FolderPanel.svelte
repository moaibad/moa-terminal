<script lang="ts">
  // The rail's Folder view: the active tab's project folder, as files and
  // as git. One rail icon rather than two, because both are about the
  // same folder and the rail already carries Sessions and Projects.
  import Icon from "../../core/ui/Icon.svelte";
  import FilesTab from "../files/FilesTab.svelte";
  import GitTab from "../git/GitTab.svelte";
  import { refresh as refreshGit, repoOf } from "../git/store.svelte";
  import { activeSession } from "../tabs/store.svelte";

  let { tab, ontab }: { tab: "files" | "git"; ontab: (t: "files" | "git") => void } = $props();

  const session = $derived(activeSession());
  const r = $derived(session ? repoOf(session.id) : null);
  const changed = $derived(r?.state?.changes.length ?? 0);

  // The Git tab's badge has to be right even while the Files tab shows,
  // so the count is kept up here as well. Reads collapse into one.
  $effect(() => {
    const id = session?.id;
    if (!id) return;
    void refreshGit(id);
    const t = setInterval(() => void refreshGit(id), 8000);
    return () => clearInterval(t);
  });
</script>

{#if !session}
  <div class="middle faint">Open a session to see its project folder.</div>
{:else}
  {#key session.id}
    <div class="tabs" role="tablist" aria-label="Folder views">
      <button role="tab" aria-selected={tab === "files"} class:on={tab === "files"} onclick={() => ontab("files")}>
        <Icon name="file" size={14} /> Files
      </button>
      <button role="tab" aria-selected={tab === "git"} class:on={tab === "git"} onclick={() => ontab("git")}>
        <Icon name="git-branch" size={14} /> Git
        {#if changed}<span class="badge">{changed}</span>{/if}
      </button>
    </div>
    <div class="pane">
      {#if tab === "files"}
        <FilesTab {session} />
      {:else}
        <GitTab {session} />
      {/if}
    </div>
  {/key}
{/if}

<style>
  .middle { flex: 1; display: flex; align-items: center; justify-content: center; text-align: center; padding: 24px; font-size: 13px; }
  .tabs { display: flex; gap: 2px; padding: 3px; margin-bottom: 8px; background: var(--input-bg); border: 1px solid var(--border); border-radius: 10px; }
  .tabs button { flex: 1; display: flex; align-items: center; justify-content: center; gap: 6px; padding: 4px; border: 0; border-radius: 8px; background: transparent; color: var(--text-3); font-size: 12.5px; }
  .tabs button.on { background: var(--bg-3); color: var(--text); font-weight: 600; }
  .badge { font-family: var(--mono, monospace); font-size: 10.5px; padding: 0 5px; border-radius: 6px; background: var(--warning-bg); color: var(--warning); }
  .pane { flex: 1; min-height: 0; display: flex; flex-direction: column; }
</style>
