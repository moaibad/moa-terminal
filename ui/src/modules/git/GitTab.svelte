<script lang="ts">
  // The Folder panel's Git tab: the branch, how far it is from its
  // upstream, what changed, and the commit. It polls while it shows,
  // because the agent in the tab commits and switches branches too.
  import Dialog from "../../core/ui/Dialog.svelte";
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import type { Session } from "../../core/types";
  import BranchMenu from "./BranchMenu.svelte";
  import type { GitChange } from "./api";
  import { commit, discard, fetch, loadLog, pull, push, refresh, repoFor, repoOf, stage, staged } from "./store.svelte";

  let { session }: { session: Session } = $props();

  const id = $derived(session.id);
  const r = $derived(repoOf(id));
  const st = $derived(r.state);
  const changes = $derived(st?.changes ?? []);
  const inCommit = $derived(staged(r));
  let switching = $state(false);
  let confirming = $state<GitChange[] | null>(null);
  // The branch menu covers the files under it, so it closes the way every
  // other menu in moa does: Escape, or a click anywhere outside it. Without
  // that, a click meant for a file landed on a branch and switched to it.
  let picker = $state<HTMLDivElement>();

  $effect(() => {
    const sid = id;
    void refresh(sid);
    void loadLog(sid);
    const t = setInterval(() => void refresh(sid), 4000);
    return () => clearInterval(t);
  });

  const unstaged = $derived(changes.filter((c) => !c.staged).map((c) => c.path));

  function dirOf(p: string) {
    const i = p.lastIndexOf("/");
    return i < 0 ? "" : p.slice(0, i);
  }
  function baseOf(p: string) {
    const i = p.lastIndexOf("/");
    return i < 0 ? p : p.slice(i + 1);
  }
  const tone = (s: string) => (s === "A" ? "add" : s === "D" || s === "U" ? "gone" : s === "?" ? "new" : "mod");

  function onwindowclick(e: MouseEvent) {
    if (switching && picker && !picker.contains(e.target as Node)) switching = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && switching && (switching = false)} />

{#if !r.loaded}
  <div class="middle"><Spinner size={18} label="Reading the folder" center /></div>
{:else if !st?.repo}
  <div class="middle faint">This project folder is not a git repository.</div>
{:else}
  <div class="branch">
    <div class="picker" bind:this={picker}>
      <button class="pick" onclick={() => (switching = !switching)} aria-expanded={switching}>
        <Icon name="git-branch" size={14} />
        <span class="name">{st.detached ? "detached" : st.branch}</span>
        <Icon name="chevron-down" size={13} />
      </button>
      {#if switching}<BranchMenu sessionId={id} onclose={() => (switching = false)} />{/if}
    </div>
    <button class="ghost ic" title="Fetch" aria-label="Fetch" disabled={!!r.busy} onclick={() => void fetch(id)}>
      <Icon name="refresh" size={15} spin={r.busy === "fetch"} />
    </button>
  </div>

  <div class="sync">
    <button disabled={!!r.busy || !st.behind} onclick={() => void pull(id)}>
      <Icon name="cloud-download" size={14} /> Pull{#if st.behind}<span class="n behind">{st.behind}</span>{/if}
    </button>
    <button disabled={!!r.busy || (!st.ahead && !!st.upstream)} onclick={() => void push(id)}>
      <Icon name="cloud-upload" size={14} /> Push{#if st.ahead}<span class="n ahead">{st.ahead}</span>{/if}
    </button>
  </div>
  {#if !st.upstream && !st.detached}
    <div class="faint small">No upstream yet — Push sets it to origin/{st.branch}.</div>
  {/if}

  <div class="label">
    <span>Changes</span>
    <span class="n">{changes.length}{st.truncated ? "+" : ""}</span>
    <span class="grow"></span>
    {#if unstaged.length}
      <button class="ghost ic" title="Stage everything" aria-label="Stage everything" disabled={!!r.busy} onclick={() => void stage(id, unstaged, true)}>
        <Icon name="plus" size={14} />
      </button>
    {/if}
    {#if changes.length}
      <button class="ghost ic" title="Discard everything" aria-label="Discard everything" disabled={!!r.busy} onclick={() => (confirming = changes)}>
        <Icon name="undo" size={14} />
      </button>
    {/if}
  </div>

  <div class="changes">
    {#each changes as c (c.path)}
      <div class="change">
        <label class="tick">
          <input type="checkbox" checked={!!c.staged} disabled={!!r.busy} aria-label={`Stage ${c.path}`}
            onchange={(e) => void stage(id, [c.path], e.currentTarget.checked)} />
        </label>
        <span class="what">
          <span class="base">{baseOf(c.path)}</span>
          <span class="dir">{dirOf(c.path)}</span>
        </span>
        <button class="ghost ic" title="Discard" aria-label={`Discard ${c.path}`} disabled={!!r.busy} onclick={() => (confirming = [c])}>
          <Icon name="undo" size={13} />
        </button>
        <span class="letter {tone(c.status)}">{c.status}</span>
      </div>
    {:else}
      <div class="faint small pad">Nothing has changed in this folder.</div>
    {/each}
  </div>

  <div class="commit">
    <textarea value={r.message} oninput={(e) => (repoFor(id).message = e.currentTarget.value)} rows="2" placeholder="Message" aria-label="Commit message"></textarea>
    <div class="go">
      <button class="primary" disabled={!!r.busy || !r.message.trim() || !inCommit.length} onclick={() => void commit(id, false)}>
        <Icon name="commit" size={14} /> Commit {inCommit.length || ""}
      </button>
      <button title="Commit and push" aria-label="Commit and push" disabled={!!r.busy || !r.message.trim() || !inCommit.length} onclick={() => void commit(id, true)}>
        <Icon name="cloud-upload" size={14} />
      </button>
    </div>
  </div>

  {#if r.busy}<div class="faint small pad">{r.busy}…</div>{/if}
  {#if r.error}<div class="err">{r.error}</div>{/if}
  {#if r.output}<div class="out">{r.output}</div>{/if}

  {#if r.log.length}
    <div class="label"><Icon name="history" size={13} /><span>History</span></div>
    <div class="log">
      {#each r.log.slice(0, 6) as c (c.sha)}
        <div class="entry">
          <span class="subject" title={c.subject}>{c.subject}</span>
          <span class="meta"><span class="sha">{c.sha}</span>{c.author ? ` · ${c.author}` : ""}</span>
        </div>
      {/each}
    </div>
  {/if}
{/if}

{#if confirming}
  {@const list = confirming}
  {@const gone = list.filter((c) => c.status === "?")}
  <Dialog title={list.length === 1 ? `Discard ${baseOf(list[0].path)}?` : `Discard ${list.length} files?`} onclose={() => (confirming = null)}>
    {#if list.length === 1}
      <code>{list[0].path}</code> goes back to what git has.
    {:else}
      {list.length} files go back to what git has.
    {/if}
    {#if gone.length}
      {gone.length === 1 ? "One of them is" : `${gone.length} of them are`} untracked, so git has nothing to put back:
      {gone.length === 1 ? "it is" : "they are"} removed from the disk.
    {/if}
    This cannot be undone, and it throws away work the agent may have just done.
    {#snippet actions()}
      <button onclick={() => (confirming = null)}>Cancel</button>
      <button class="danger" onclick={() => { const paths = list.map((c) => c.path); confirming = null; void discard(id, paths); }}>Discard</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .middle { flex: 1; display: flex; align-items: center; justify-content: center; text-align: center; padding: 24px; font-size: 13px; }
  .branch { display: flex; align-items: center; gap: 4px; padding-bottom: 6px; }
  .picker { position: relative; flex: 1; min-width: 0; }
  .pick { width: 100%; display: flex; align-items: center; gap: 6px; padding: 4px 8px; background: var(--input-bg); border: 1px solid var(--border-strong); border-radius: 8px; color: var(--text); text-align: left; }
  .pick .name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-family: var(--mono, monospace); font-size: 12px; }
  .sync { display: flex; gap: 6px; }
  .sync button { flex: 1; display: flex; align-items: center; justify-content: center; gap: 6px; padding: 5px; font-size: 12.5px; }
  .n { font-family: var(--mono, monospace); font-size: 11px; color: var(--text-3); }
  .n.ahead { color: var(--warning); }
  .n.behind { color: var(--success); }
  .label { display: flex; align-items: center; gap: 6px; padding: 10px 4px 4px; font-size: 10.5px; letter-spacing: .07em; text-transform: uppercase; color: var(--text-3); }
  .grow { flex: 1; }
  .changes { flex: 1; min-height: 60px; overflow: auto; display: flex; flex-direction: column; gap: 1px; }
  .change { display: flex; align-items: center; gap: 7px; padding: 2px 4px; border-radius: 7px; }
  .change:hover { background: var(--bg-2); }
  .tick { display: flex; flex: none; }
  .what { flex: 1; min-width: 0; display: flex; flex-direction: column; line-height: 1.25; }
  .base { font-size: 12.5px; color: var(--text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .dir { font-family: var(--mono, monospace); font-size: 10px; color: var(--text-3); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .letter { flex: none; width: 12px; text-align: center; font-family: var(--mono, monospace); font-size: 10.5px; color: var(--text-3); }
  .letter.mod { color: var(--warning); }
  .letter.add { color: var(--success); }
  .letter.gone { color: var(--danger); }
  .commit { display: flex; flex-direction: column; gap: 6px; padding-top: 8px; border-top: 1px solid var(--border); }
  .commit textarea { resize: none; padding: 6px 9px; font-size: 12.5px; background: var(--input-bg); border: 1px solid var(--border); border-radius: 8px; color: var(--text); outline: none; font-family: inherit; }
  .go { display: flex; gap: 6px; }
  .go .primary { flex: 1; display: flex; align-items: center; justify-content: center; gap: 6px; }
  .err { font-size: 12px; color: var(--danger); padding: 6px 4px; white-space: pre-wrap; }
  .out { font-family: var(--mono, monospace); font-size: 11px; color: var(--text-3); padding: 6px 4px; white-space: pre-wrap; max-height: 90px; overflow: auto; }
  .pad { padding: 8px 4px; }
  .log { display: flex; flex-direction: column; gap: 4px; }
  .entry { display: flex; flex-direction: column; line-height: 1.3; }
  .subject { font-size: 12.5px; color: var(--text-2); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .meta { font-size: 10.5px; color: var(--text-3); }
  .sha { font-family: var(--mono, monospace); }
</style>
