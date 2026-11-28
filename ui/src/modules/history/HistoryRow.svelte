<script lang="ts">
  // One past conversation: click to resume; rename and delete on hover.
  import Dialog from "../../core/ui/Dialog.svelte";
  import Icon from "../../core/ui/Icon.svelte";
  import ProviderChip from "../../core/ui/ProviderChip.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import type { HistoryEntry, Profile, Project } from "../../core/types";
  import { tabs } from "../tabs/store.svelte";
  import { deleteHistory, relTime, renameHistory } from "./api";

  // subtitle: shown faint after the title (the project, in the flat list).
  let { entry, project, profile, onpick, onchanged, compact = false, subtitle = "" }: {
    entry: HistoryEntry;
    project: Project;
    profile: Profile;
    onpick: (id: string) => void;
    onchanged: () => void;
    compact?: boolean;
    subtitle?: string;
  } = $props();

  let editing = $state(false);
  let title = $state("");
  let confirming = $state(false);
  let error = $state("");
  let input = $state<HTMLInputElement>();
  // Deleting a conversation that is open closes its tab first.
  const open = $derived(tabs.sessions.some((s) => s.agentSessionId === entry.id));

  // Set once Enter, Escape or blur decided the edit, so the blur that follows
  // Enter (the input disappears) or Escape doesn't save again, or at all.
  let settled = false;

  function startRename() {
    title = entry.title;
    error = "";
    settled = false;
    editing = true;
    queueMicrotask(() => input?.select());
  }

  function cancelRename() {
    settled = true;
    editing = false;
  }

  async function saveRename() {
    if (settled) return;
    settled = true;
    const t = title.trim();
    if (!t || t === entry.title) {
      editing = false;
      return;
    }
    try {
      await renameHistory(project.id, profile.id, entry.id, t);
      editing = false;
      onchanged();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
      settled = false; // still editing: let the user retry or cancel
    }
  }

  async function remove() {
    confirming = false;
    try {
      await deleteHistory(project.id, profile.id, entry.id);
      onchanged();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.key === "Enter") {
      e.preventDefault();
      void saveRename();
    } else if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      cancelRename();
    }
  }
</script>

<div class="row" class:compact>
  {#if editing}
    <input bind:this={input} bind:value={title} {onkeydown} onblur={() => void saveRename()} aria-label="Conversation title" />
  {:else}
    <button class="ghost pick" onclick={() => onpick(entry.id)} title={`${profile.name} · ${entry.title}`}>
      {#if compact}<ProviderLogo provider={profile.provider} size={13} />{:else}<ProviderChip provider={profile.provider} name={profile.name} />{/if}
      <span class="t">{entry.title}</span>
      {#if subtitle}<span class="faint sub">{subtitle}</span>{/if}
      {#if open}<span class="dot" title="Open in a tab"></span>{/if}
      <span class="faint when">{relTime(entry.updatedAt)}</span>
    </button>
    <span class="acts">
      {#if profile.capabilities.historyRename}
        <button class="ghost act" title="Rename" onclick={startRename}><Icon name="pencil" size={12} /></button>
      {/if}
      {#if profile.capabilities.historyDelete}
        <button class="ghost act" title="Delete" onclick={() => (confirming = true)}><Icon name="trash" size={12} /></button>
      {/if}
    </span>
  {/if}
</div>
{#if error}<div class="err">{error}</div>{/if}

{#if confirming}
  <Dialog title="Delete this conversation?" onclose={() => (confirming = false)}>
    “{entry.title}” will be permanently deleted from {profile.name}'s history. This can't be undone.
    {#if open}<br /><br />It is open in a tab: the tab will be closed and its agent stopped first.{/if}
    {#snippet actions()}
      <button onclick={() => (confirming = false)}>Cancel</button>
      <button class="danger" onclick={() => void remove()}>Delete</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .row { display: flex; align-items: center; gap: 2px; border-radius: var(--radius); padding-right: 4px; min-height: 32px; }
  .row:hover { background: var(--bg-2); }
  /* One shape: the row is highlighted as a whole, never its parts (the
     global button hover drew a second, darker block inside it). */
  .pick { flex: 1; min-width: 0; display: flex; align-items: center; gap: 8px; border: 0; padding: 8px 8px; text-align: left; }
  .pick:hover, .act:hover { background: transparent; }
  .compact .pick { padding: 7px 6px; font-size: 13px; }
  .t { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--text); }
  .sub { flex: none; max-width: 40%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 11px; }
  .dot { flex: none; width: 6px; height: 6px; border-radius: 50%; background: var(--accent); }
  .acts { display: none; flex: none; }
  .row:hover .acts, .row:focus-within .acts { display: flex; }
  .row:hover .when { display: none; }
  .act { border: 0; padding: 2px 4px; color: var(--text-2); }
  .act:hover { color: var(--text); }
  input { flex: 1; min-width: 0; padding: 2px 6px; font-size: 12px; }
  .err { color: var(--danger); font-size: 11px; padding: 0 4px; }
</style>
