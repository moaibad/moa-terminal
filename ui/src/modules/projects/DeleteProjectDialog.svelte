<script lang="ts">
  // Asks before deleting a project and shows what goes with it: its open
  // tabs (closed, their agents stopped) and, if the user keeps the box
  // ticked, every conversation of every provider in it, permanently. The
  // project's folder and files are never touched.
  import { rpc } from "../../core/rpc";
  import Dialog from "../../core/ui/Dialog.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import type { Project } from "../../core/types";
  import { deleteHistory, listAllHistory, type ProfileEntry } from "../history/api";
  import { config, loadConfig } from "../profiles/store.svelte";
  import { closeSession, tabs } from "../tabs/store.svelte";
  import { removeProject, type Conversation, type RemovalResult } from "./remove";

  let { project, onclose }: { project: Project; onclose: () => void } = $props();

  const profiles = $derived(config.snap?.profiles ?? []);
  // Every tab of the project, terminals and exited ones included.
  const projectTabs = $derived(tabs.sessions.filter((s) => s.projectId === project.id));
  const running = $derived(projectTabs.filter((s) => s.state === "running").length);

  let entries = $state<ProfileEntry[] | null>(null);
  let alsoConversations = $state(true);
  let working = $state(false);
  let progress = $state("");
  let result = $state<RemovalResult | null>(null);

  // Only providers that can delete count; the others' conversations stay.
  const deletable = $derived((entries ?? []).filter((e) => e.profile.capabilities.historyDelete));
  const perProfile = $derived.by(() => {
    const m = new Map<string, { name: string; provider: string; n: number }>();
    for (const e of deletable) {
      const cur = m.get(e.profile.id) ?? { name: e.profile.name, provider: e.profile.provider, n: 0 };
      cur.n++;
      m.set(e.profile.id, cur);
    }
    return [...m.values()];
  });

  $effect(() => {
    let live = true;
    listAllHistory(project.id, profiles, 0)
      .then((es) => live && (entries = es))
      .catch(() => live && (entries = []));
    return () => (live = false);
  });

  async function confirm() {
    working = true;
    const byKey = new Map(deletable.map((e) => [`${e.profile.id}\n${e.entry.id}`, e]));
    const conversations: Conversation[] = alsoConversations ? deletable.map((e) => ({ id: `${e.profile.id}\n${e.entry.id}`, title: e.entry.title, profile: e.profile.name })) : [];
    result = await removeProject(projectTabs.map((s) => s.id), conversations, {
      closeTab: closeSession,
      deleteConversation: async (c) => {
        const e = byKey.get(c.id);
        if (e) await deleteHistory(project.id, e.profile.id, e.entry.id);
      },
      removeFromConfig: () => rpc.call("config.removeProject", { projectId: project.id }),
      progress: (t) => (progress = t),
    });
    working = false;
    // The dialog lives in the project's row, which the reload removes: with
    // something to report, reload only once it was read.
    if (result.ok && !result.failed.length) await finish();
  }

  async function finish() {
    if (result?.ok) await loadConfig();
    onclose();
  }
</script>

<Dialog title={result ? (result.ok ? `“${project.name}” was deleted` : "The project was not deleted") : `Delete “${project.name}”?`} onclose={() => !working && void finish()}>
  {#if result}
    {#if !result.ok}
      <p class="err">{result.error}</p>
    {:else if result.failed.length}
      <p>These conversations could not be deleted and are still in their agent's history:</p>
      <ul class="failed">
        {#each result.failed as f (f.c.id)}<li><b>{f.c.title}</b> <span class="faint">({f.c.profile}): {f.error}</span></li>{/each}
      </ul>
    {/if}
  {:else}
    <p>The project leaves moa. <b>Its folder and files are not touched.</b></p>
    {#if projectTabs.length}
      <p>{projectTabs.length} open tab{projectTabs.length > 1 ? "s" : ""} will be closed{running ? `, and ${running === 1 ? "its agent or terminal" : "their agents and terminals"} stopped` : ""}.</p>
    {/if}
    <label class="opt">
      <input type="checkbox" bind:checked={alsoConversations} disabled={working} />
      <span>
        Also delete its conversations, <b>permanently</b>
        {#if entries === null}<Spinner size={12} />{:else if !deletable.length}<span class="faint">(there are none)</span>{/if}
      </span>
    </label>
    {#if alsoConversations && perProfile.length}
      <div class="counts">
        {#each perProfile as p (p.name)}
          <span class="count"><ProviderLogo provider={p.provider} size={12} /> {p.name}: {p.n}</span>
        {/each}
      </div>
      <p class="faint small">They are deleted from each agent's own history and can't be brought back.</p>
    {:else if !alsoConversations}
      <p class="faint small">Its conversations stay in each agent's history and come back if you add this folder again.</p>
    {/if}
    {#if working}<p class="faint small">{progress}</p>{/if}
  {/if}
  {#snippet actions()}
    {#if result}
      <button onclick={() => void finish()}>Close</button>
    {:else}
      <button onclick={onclose} disabled={working}>Cancel</button>
      <button class="danger" onclick={() => void confirm()} disabled={working || entries === null}>
        {working ? "Deleting…" : alsoConversations && deletable.length ? `Delete project and ${deletable.length} conversation${deletable.length > 1 ? "s" : ""}` : "Delete project"}
      </button>
    {/if}
  {/snippet}
</Dialog>

<style>
  p { margin: 0 0 8px; }
  .opt { display: flex; gap: 8px; align-items: flex-start; margin: 10px 0 6px; color: var(--text); cursor: pointer; }
  .opt input { margin-top: 3px; }
  .counts { display: flex; flex-wrap: wrap; gap: 6px; margin: 4px 0 8px 24px; }
  .count { display: inline-flex; align-items: center; gap: 5px; padding: 2px 8px; border: 1px solid var(--border-strong); border-radius: 999px; font-size: 12px; color: var(--text); }
  .small { font-size: 12px; }
  .err { color: var(--danger); }
  .failed { margin: 0; padding-left: 18px; max-height: 180px; overflow: auto; font-size: 12px; }
</style>
