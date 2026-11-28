<script lang="ts">
  // The model chip in the chat bar. Picks are drafted, then Apply restarts
  // the tab with --model/--effort: a fresh session while there is no
  // conversation yet, otherwise the same conversation resumed. The pick is
  // also remembered for the profile's next sessions.
  import Icon from "../../core/ui/Icon.svelte";
  import type { Session } from "../../core/types";
  import { chats } from "../chat/store.svelte";
  import { relaunch } from "../tabs/store.svelte";
  import { loadModels, modelLabel, models, remember } from "./store.svelte";

  let { session }: { session: Session } = $props();

  let open = $state(false);
  let query = $state("");
  let draft = $state({ model: "", effort: "" });
  let root = $state<HTMLDivElement>();
  let search = $state<HTMLInputElement>();

  const list = $derived(models.lists[session.profileId]);
  const chat = $derived(chats[session.id]);
  // A resumed or continued tab has a conversation even before its
  // transcript loads; treating it as empty would open a NEW session and
  // close the resumed one. A failed transcript also counts as started.
  const started = $derived(session.mode !== "new" || (chat?.messages.length ?? 0) > 0 || !!chat?.error);
  // A new tab with a transcript not loaded yet may still have a conversation
  // (e.g. after the window reopened), so wait rather than guess.
  const unknown = $derived(!started && !chat?.ready);
  const busy = $derived(chat?.busy ?? false);
  const blocked = $derived(
    session.state !== "running"
      ? "The session has ended."
      : unknown
        ? "Loading the conversation. Try again in a moment."
      : busy
        ? "The agent is working. Pick again once it is done."
        : started && list?.resumeKeepsModel
          ? "This agent keeps a conversation's model on restart. Switch it with /models in the terminal."
          : started && !session.agentSessionId
            ? "This conversation can't be resumed yet. Try again in a moment."
            : "",
  );
  const changed = $derived(draft.model !== (session.model ?? "") || draft.effort !== (session.effort ?? ""));
  const label = $derived(modelLabel(session.profileId, session.model ?? "", session.effort ?? "", session.modelName));
  const shown = $derived.by(() => {
    const q = query.trim().toLowerCase();
    const ms = list?.models ?? [];
    return q ? ms.filter((m) => m.id.toLowerCase().includes(q) || m.name.toLowerCase().includes(q)) : ms;
  });

  function toggle() {
    open = !open;
    if (open) {
      query = "";
      draft = { model: session.model ?? "", effort: session.effort ?? "" };
      loadModels(session.profileId);
      queueMicrotask(() => search?.focus());
    }
  }

  function apply() {
    if (!changed || blocked) return;
    const c = { ...draft };
    remember(session.profileId, c);
    open = false;
    void relaunch(session, c, started);
  }

  function onwindowclick(e: MouseEvent) {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && open && (open = false)} />

<div class="wrap" bind:this={root}>
  <button class="ghost chip" onclick={toggle} title="Model and effort" aria-expanded={open}>
    {label} <Icon name="chevron-down" size={11} />
  </button>
  {#if open}
    <div class="pop">
      {#if (list?.models.length ?? 0) > 10}
        <input bind:this={search} class="search" placeholder="Search models" bind:value={query} />
      {/if}
      <div class="list">
        {#if !query}
          <button class="ghost opt" class:on={draft.model === ""} onclick={() => (draft.model = "")}>
            <span>Default</span><span class="faint">the agent's own setting</span>
          </button>
        {/if}
        {#each shown as m (m.id)}
          <button class="ghost opt" class:on={draft.model === m.id} onclick={() => (draft.model = m.id)} title={m.id}>
            <span>{m.name}</span>{#if m.name !== m.id}<span class="faint id">{m.id}</span>{/if}
          </button>
        {/each}
        {#if list?.loading}
          <div class="faint note"><Icon name="loader" size={12} spin /> Loading models…</div>
        {:else if list?.error}
          <div class="err note">{list.error}</div>
        {:else if query && !shown.length}
          <div class="faint note">No model matches.</div>
        {/if}
      </div>
      {#if list?.efforts.length}
        <div class="efforts">
          <span class="faint">Effort</span>
          <button class="ghost eff" class:on={draft.effort === ""} onclick={() => (draft.effort = "")}>default</button>
          {#each list.efforts as e (e)}
            <button class="ghost eff" class:on={draft.effort === e} onclick={() => (draft.effort = e)}>{e}</button>
          {/each}
        </div>
      {/if}
      <div class="foot">
        <span class="faint">
          {blocked || (started ? "Restarts this tab and resumes this conversation." : "Restarts this tab (no conversation yet).")}
        </span>
        <button class="primary" disabled={!changed || !!blocked} onclick={apply}>Apply</button>
      </div>
    </div>
  {/if}
</div>

<style>
  .wrap { position: relative; }
  .chip { display: flex; align-items: center; gap: 4px; padding: 3px 7px; font-size: 12px; color: var(--text-2); border-radius: 6px; white-space: nowrap; max-width: 260px; overflow: hidden; text-overflow: ellipsis; }
  .chip:hover { color: var(--text); background: var(--bg-2); }
  .pop {
    position: absolute; bottom: calc(100% + 8px); left: 0; z-index: 40; width: 340px; display: flex; flex-direction: column; gap: 6px;
    padding: 8px; background: var(--bg-1); border: 1px solid var(--border-strong); border-radius: 10px; box-shadow: 0 8px 28px rgba(0, 0, 0, 0.45);
  }
  .search { width: 100%; }
  .list { display: flex; flex-direction: column; gap: 1px; max-height: 280px; overflow: auto; }
  .opt { display: flex; justify-content: space-between; gap: 10px; text-align: left; padding: 5px 8px; font-size: 12.5px; }
  .opt.on { background: var(--accent-bg); color: var(--text); }
  .id { font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .efforts { display: flex; flex-wrap: wrap; align-items: center; gap: 3px; border-top: 1px solid var(--border); padding-top: 6px; font-size: 12px; }
  .efforts .faint { margin-right: 4px; }
  .eff { padding: 2px 7px; font-size: 12px; }
  .eff.on { background: var(--accent-bg); color: var(--text); }
  .note { padding: 6px 8px; font-size: 12px; display: flex; gap: 6px; align-items: center; }
  .err { color: var(--danger); }
  .foot { display: flex; align-items: center; justify-content: space-between; gap: 10px; font-size: 11.5px; border-top: 1px solid var(--border); padding-top: 6px; }
  .foot button { padding: 3px 12px; flex: none; }
</style>
