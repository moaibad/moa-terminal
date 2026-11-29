<script lang="ts">
  // Every conversation of every project and provider in one list, newest
  // first (the sidebar's Sessions tab). Clicking one resumes it, or shows
  // its tab when it is already open.
  import Icon from "../../core/ui/Icon.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import SkeletonRows from "../../core/ui/SkeletonRows.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import type { Profile, Project } from "../../core/types";
  import { config } from "../profiles/store.svelte";
  import { openSession, tabs } from "../tabs/store.svelte";
  import { listAllHistory, type ProfileEntry } from "./api";
  import HistoryRow from "./HistoryRow.svelte";

  const PAGE = 30;

  interface Row extends ProfileEntry { project: Project }

  const profiles = $derived(config.snap?.profiles ?? []);
  const projects = $derived((config.snap?.projects ?? []).filter((p) => !p.missing));
  let rows = $state<Row[]>([]);
  let more = $state(false);
  let loading = $state(false);
  let shown = $state(PAGE);
  let query = $state("");
  let asked = $state(""); // the query the list was loaded for (debounced)
  let reloads = $state(0);
  let picking = $state(false); // the New menu is open
  let menuRoot = $state<HTMLDivElement>();

  $effect(() => {
    const q = query.trim();
    const t = setTimeout(() => (asked = q), q ? 250 : 0);
    return () => clearTimeout(t);
  });

  // Each project lists at most `shown` of its newest, so the merged first
  // `shown` are exact; one more than shown tells whether to offer more.
  $effect(() => {
    void reloads;
    const ps = projects;
    const prs = profiles;
    const n = shown;
    const q = asked;
    loading = true;
    let live = true;
    Promise.all(ps.map((p) => listAllHistory(p.id, prs, n + 1, q).then((es) => es.map((e) => ({ ...e, project: p })))))
      .then((lists) => {
        if (!live) return;
        const all = lists.flat().sort((a, b) => (Date.parse(b.entry.updatedAt) || 0) - (Date.parse(a.entry.updatedAt) || 0));
        more = all.length > n;
        rows = all.slice(0, n);
      })
      .finally(() => live && (loading = false));
    return () => (live = false);
  });

  // The filter narrows what is shown at once; the daemon's filtered listing
  // (which also finds older matches) replaces it when it arrives.
  const visible = $derived.by(() => {
    const q = query.trim().toLowerCase();
    return q ? rows.filter((r) => r.entry.title.toLowerCase().includes(q)) : rows;
  });

  // A tab opening, closing or naming its conversation changes the list;
  // reload once things settle (tabs update every few seconds).
  const tabsSig = $derived(tabs.sessions.map((s) => `${s.id}:${s.agentSessionId}:${s.name ?? ""}`).join("|"));
  let seenSig: string | undefined;
  $effect(() => {
    const sig = tabsSig;
    if (seenSig === undefined || sig === seenSig) {
      seenSig = sig;
      return;
    }
    seenSig = sig;
    const t = setTimeout(() => reloads++, 1500);
    return () => clearTimeout(t);
  });

  function resume(r: Row) {
    void openSession(r.project.id, r.profile.id, "resume", r.entry.id);
  }

  function start(project: Project, p: Profile) {
    picking = false;
    void openSession(project.id, p.id, "new");
  }

  function onwindowclick(e: MouseEvent) {
    if (picking && menuRoot && !menuRoot.contains(e.target as Node)) picking = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && (picking = false)} />

<div class="top">
  <input class="filter" placeholder="Filter conversations" bind:value={query} aria-label="Filter conversations" />
  <div class="new" bind:this={menuRoot}>
    <button class="ghost newbtn" title="New session" onclick={() => (picking = !picking)} disabled={!profiles.length || tabs.busyCreate} aria-expanded={picking}>
      <Icon name="plus" size={14} /> New
    </button>
    {#if picking}
      <div class="menu" role="menu">
        <div class="faint small">New session in…</div>
        {#each projects as p (p.id)}
          <div class="proj">
            <span class="pname" class:scratch={p.scratch} title={p.dir}>{p.name}</span>
            <span class="pvs">
              {#each profiles as pr (pr.id)}
                <button class="ghost pv" role="menuitem" title={`New ${pr.name} session in ${p.name}`} onclick={() => start(p, pr)}>
                  <ProviderLogo provider={pr.provider} size={14} />
                </button>
              {/each}
            </span>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</div>

<div class="list">
  {#each visible as r (r.project.id + r.profile.id + r.entry.id)}
    <HistoryRow entry={r.entry} project={r.project} profile={r.profile} subtitle={r.project.name} onpick={() => resume(r)} onchanged={() => reloads++} compact />
  {:else}
    {#if loading}
      <SkeletonRows rows={5} label="Loading conversations" />
    {:else}
      <div class="faint small empty">{query.trim() ? "No conversation matches." : "No conversations yet."}</div>
    {/if}
  {/each}
  {#if more}
    <button class="link ghost" onclick={() => (shown += PAGE)} disabled={loading}>{#if loading}<Spinner size={14} />{:else}Show more{/if}</button>
  {/if}
</div>

<style>
  .top { display: flex; gap: 4px; align-items: center; margin-bottom: 6px; }
  .filter { flex: 1; min-width: 0; padding: 4px 8px; font-size: 12px; }
  .new { position: relative; flex: none; }
  .newbtn { display: flex; align-items: center; gap: 4px; padding: 3px 8px; font-size: 12px; color: var(--text-2); }
  .menu {
    position: absolute; right: 0; top: calc(100% + 4px); z-index: 20; width: 230px; max-height: 320px; overflow: auto;
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); padding: var(--menu-pad); box-shadow: var(--pop-shadow);
  }
  .proj { display: flex; align-items: center; gap: 6px; padding: 3px 6px; border-radius: var(--menu-item-radius); }
  .proj:hover { background: var(--bg-3); }
  .pname { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 12px; }
  .pname.scratch { font-style: italic; }
  .pvs { display: flex; gap: 2px; flex: none; }
  .pv { display: flex; padding: 3px; border: 0; }
  .list { display: flex; flex-direction: column; gap: 1px; }
  .small { font-size: 12px; }
  .empty { padding: 6px 4px; }
  .link { align-self: flex-start; font-size: 12px; color: var(--text-2); padding: 4px; margin-top: 2px; }
</style>
