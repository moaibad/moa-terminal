<script lang="ts">
  // One line of git over the chat bar: which branch, how far from its
  // upstream, how much has changed, and a commit without leaving the
  // conversation — which is the moment it is usually wanted, right after
  // the agent has finished something.
  //
  // The files themselves stay in the Git tab: this is the quick path, not
  // a second copy of the panel.
  import Icon from "../../core/ui/Icon.svelte";
  import type { Session } from "../../core/types";
  import { commit, loadLog, pull, push, refresh, repoFor, repoOf, staged } from "./store.svelte";

  let { session, onopenpanel }: { session: Session; onopenpanel: () => void } = $props();

  const id = $derived(session.id);
  const r = $derived(repoOf(id));
  const st = $derived(r.state);
  const inCommit = $derived(staged(r));
  let open = $state(false);
  // Same as every other popover in moa: Escape, or a click outside the card
  // and its button, closes it. The message typed into it is kept in the
  // repo's state, so nothing is lost by closing.
  let card = $state<HTMLDivElement>();
  let trigger = $state<HTMLButtonElement>();

  // Slower than the Git tab's own poll: the strip only shows counts, and
  // the two share one read anyway.
  $effect(() => {
    const sid = id;
    void refresh(sid);
    const t = setInterval(() => void refresh(sid), 8000);
    return () => clearInterval(t);
  });

  function onwindowclick(e: MouseEvent) {
    const t = e.target as Node;
    if (open && card && !card.contains(t) && trigger && !trigger.contains(t)) open = false;
  }

  async function send(alsoPush: boolean) {
    await commit(id, alsoPush);
    if (!repoFor(id).error) {
      open = false;
      void loadLog(id);
    }
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && open && (open = false)} />

{#if st?.repo}
  <div class="strip">
    <button class="branch" title="Open the Git tab" onclick={onopenpanel}>
      <Icon name="git-branch" size={13} />
      <span class="name">{st.detached ? "detached" : st.branch}</span>
    </button>
    {#if st.behind}
      <button class="count behind" title={`Pull ${st.behind}`} disabled={!!r.busy} onclick={() => void pull(id)}>
        <Icon name="arrow-down" size={12} />{st.behind}
      </button>
    {/if}
    {#if st.ahead}
      <button class="count ahead" title={`Push ${st.ahead}`} disabled={!!r.busy} onclick={() => void push(id)}>
        <Icon name="arrow-up" size={12} />{st.ahead}
      </button>
    {/if}
    {#if st.changes.length}
      <button class="changed" onclick={onopenpanel}>{st.changes.length} changed</button>
    {/if}
    <span class="grow"></span>
    {#if r.busy}<span class="faint small">{r.busy}…</span>{/if}
    <button class="commit" bind:this={trigger} disabled={!!r.busy || !inCommit.length} onclick={() => (open = !open)} aria-expanded={open}>
      <Icon name="commit" size={13} /> Commit{#if inCommit.length}<span class="n">{inCommit.length}</span>{/if}
    </button>

    {#if open}
      <div class="card moa-pop" bind:this={card} role="dialog" aria-label="Commit">
        <!-- svelte-ignore a11y_autofocus -->
        <textarea value={r.message} autofocus rows="2" placeholder="Message" aria-label="Commit message"
          oninput={(e) => (repoFor(id).message = e.currentTarget.value)}
          onkeydown={(e) => { if ((e.metaKey || e.ctrlKey) && e.key === "Enter") void send(false); }}></textarea>
        <div class="go">
          <span class="faint small">{inCommit.length} staged</span>
          <button onclick={() => void send(false)} disabled={!r.message.trim()}>Commit</button>
          <button class="primary" onclick={() => void send(true)} disabled={!r.message.trim()}>Commit and push</button>
        </div>
        {#if r.error}<div class="err">{r.error}</div>{/if}
      </div>
    {/if}
  </div>
{/if}

<style>
  .strip { position: relative; display: flex; align-items: center; gap: 6px; padding: 5px 8px; margin: 0 2px 4px; background: var(--input-bg); border: 1px solid var(--border); border-radius: 10px; }
  .branch { display: flex; align-items: center; gap: 5px; padding: 2px 6px; border: 0; border-radius: 7px; background: var(--bg-2); color: var(--text); }
  .branch .name { font-family: var(--mono, monospace); font-size: 12px; max-width: 160px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .count { display: flex; align-items: center; gap: 2px; padding: 2px 5px; border: 0; border-radius: 7px; background: transparent; font-family: var(--mono, monospace); font-size: 11.5px; }
  .count.ahead { color: var(--warning); }
  .count.behind { color: var(--success); }
  .changed { padding: 2px 6px; border: 0; border-radius: 7px; background: transparent; color: var(--text-2); font-size: 12px; }
  .grow { flex: 1; }
  .commit { display: flex; align-items: center; gap: 5px; padding: 3px 9px; font-size: 12px; }
  .n { font-family: var(--mono, monospace); font-size: 11px; color: var(--text-3); }
  .card {
    position: absolute; left: 0; right: 0; bottom: calc(100% + 6px); z-index: 20;
    display: flex; flex-direction: column; gap: 7px; padding: 10px;
    border: 1px solid var(--pop-border); border-radius: var(--pop-radius);
  }
  .card textarea { resize: none; padding: 6px 9px; font-size: 12.5px; font-family: inherit; background: var(--input-bg); border: 1px solid var(--border); border-radius: 8px; color: var(--text); outline: none; }
  .go { display: flex; align-items: center; gap: 8px; }
  .go .faint { flex: 1; }
  .err { font-size: 12px; color: var(--danger); white-space: pre-wrap; }
</style>
