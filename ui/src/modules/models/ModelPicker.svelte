<script lang="ts">
  // The model chip in the chat bar. Before the first message, picking a
  // model restarts the session with it (nothing is lost yet). After that the
  // pick is remembered for new sessions: the agent's own /model switches a
  // running conversation.
  import Icon from "../../core/ui/Icon.svelte";
  import type { Session } from "../../core/types";
  import { chats } from "../chat/store.svelte";
  import { relaunch } from "../tabs/store.svelte";
  import { choiceFor, loadModels, modelLabel, models, remember } from "./store.svelte";

  let { session }: { session: Session } = $props();

  let open = $state(false);
  let query = $state("");
  let root = $state<HTMLDivElement>();
  let search = $state<HTMLInputElement>();

  const list = $derived(models.lists[session.profileId]);
  const started = $derived((chats[session.id]?.messages.length ?? 0) > 0);
  const canRestart = $derived(!started && session.state === "running");
  // What the picker marks: the tab's own launch options while they can still
  // change, otherwise what new sessions will get.
  const current = $derived(canRestart ? { model: session.model ?? "", effort: session.effort ?? "" } : choiceFor(session.profileId));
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
      loadModels(session.profileId);
      queueMicrotask(() => search?.focus());
    }
  }

  function pick(model: string, effort: string) {
    const c = { model, effort };
    remember(session.profileId, c);
    if (canRestart && (model !== (session.model ?? "") || effort !== (session.effort ?? ""))) {
      open = false;
      void relaunch(session, c);
    }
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
          <button class="ghost opt" class:on={current.model === ""} onclick={() => pick("", current.effort)}>
            <span>Default</span><span class="faint">the agent's own setting</span>
          </button>
        {/if}
        {#each shown as m (m.id)}
          <button class="ghost opt" class:on={current.model === m.id} onclick={() => pick(m.id, current.effort)} title={m.id}>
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
          <button class="ghost eff" class:on={current.effort === ""} onclick={() => pick(current.model, "")}>default</button>
          {#each list.efforts as e (e)}
            <button class="ghost eff" class:on={current.effort === e} onclick={() => pick(current.model, e)}>{e}</button>
          {/each}
        </div>
      {/if}
      <div class="faint foot">
        {canRestart ? "Picking restarts this tab with the new model (no conversation yet)." : "Applies to new sessions. To switch this conversation, use /model in the terminal."}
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
  .foot { font-size: 11.5px; border-top: 1px solid var(--border); padding-top: 6px; }
</style>
