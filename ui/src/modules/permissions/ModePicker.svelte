<script lang="ts">
  // The permission mode chip in the chat bar ("Ask first", "Accept edits"…).
  // Like the model chip: a pick is drafted, then Apply restarts the tab in
  // that mode (a fresh session while there is no conversation yet, otherwise
  // the same conversation resumed) and remembers it for the profile. Modes
  // that run without asking are offered only on profiles with
  // skipPermissions.
  import Icon from "../../core/ui/Icon.svelte";
  import type { Session } from "../../core/types";
  import { chats } from "../chat/store.svelte";
  import { remember } from "../models/store.svelte";
  import { profileById } from "../profiles/store.svelte";
  import { relaunch } from "../tabs/store.svelte";
  import { allowed, currentMode, restartBlock } from "./options";

  let { session }: { session: Session } = $props();

  let open = $state(false);
  let draft = $state("");
  let root = $state<HTMLDivElement>();

  const profile = $derived(profileById(session.profileId));
  const options = $derived(profile?.permissions ?? []);
  const current = $derived(currentMode(profile, session.permission ?? ""));
  const chat = $derived(chats[session.id]);
  // See ModelPicker: a resumed or continued tab has a conversation before
  // its transcript loads, and a new one may have one after the window
  // reopened, so an unloaded transcript waits instead of guessing.
  const started = $derived(session.mode !== "new" || (chat?.messages.length ?? 0) > 0 || !!chat?.error);
  const blocked = $derived(
    restartBlock({
      running: session.state === "running",
      started,
      unknown: !started && !chat?.ready,
      busy: chat?.busy ?? false,
      resumable: !!session.agentSessionId,
    }),
  );
  const changed = $derived(!!draft && draft !== current?.id);

  function toggle() {
    open = !open;
    if (open) draft = current?.id ?? "";
  }

  function apply() {
    if (!changed || blocked) return;
    const permission = draft;
    remember(session.profileId, { permission });
    open = false;
    void relaunch(session, { model: session.model ?? "", effort: session.effort ?? "", permission }, started);
  }

  function onwindowclick(e: MouseEvent) {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && open && (open = false)} />

{#if current}
  <div class="wrap" bind:this={root}>
    <button class="ghost chip" onclick={toggle} title="Permission mode{current.note ? `: ${current.note}` : ''}" aria-expanded={open}>
      <span class="label">{current.name}</span><Icon name="chevron-down" size={11} />
    </button>
    {#if open}
      <div class="pop">
        <div class="list">
          {#each options as o (o.id)}
            {@const ok = allowed(profile, o)}
            <button
              class="ghost opt"
              class:on={draft === o.id}
              disabled={!ok}
              title={ok ? o.id : "Runs without asking: turn on skipPermissions for this profile in the config to use it."}
              onclick={() => (draft = o.id)}
            >
              <span class="name">{o.name}</span>
              <span class="faint note">{ok ? (o.note ?? "") : "Needs skipPermissions on this profile"}</span>
            </button>
          {/each}
        </div>
        <div class="foot">
          <span class="faint">
            {blocked || (started ? "Restarts this tab and resumes this conversation." : "Restarts this tab (no conversation yet).")}
          </span>
          <button class="primary" disabled={!changed || !!blocked} onclick={apply}>Apply</button>
        </div>
      </div>
    {/if}
  </div>
{/if}

<style>
  /* Shrinks with the chat bar (the Browser pane can take most of the
     window): the label ends in an ellipsis rather than spilling out. */
  .wrap { position: relative; min-width: 46px; flex: 0 1 auto; }
  .chip { display: flex; align-items: center; gap: 5px; padding: 3px 9px; font-size: 12px; color: var(--text); background: var(--bg-1); border: 1px solid var(--border); border-radius: 8px; white-space: nowrap; max-width: 100%; min-width: 0; overflow: hidden; }
  .label { overflow: hidden; text-overflow: ellipsis; min-width: 0; }
  .chip:hover { background: var(--bg-2); border-color: var(--border-strong); }
  .pop {
    position: absolute; bottom: calc(100% + 8px); left: 0; z-index: 40; width: 340px; display: flex; flex-direction: column; gap: 6px;
    padding: var(--menu-pad); background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); box-shadow: var(--pop-shadow);
  }
  .list { display: flex; flex-direction: column; gap: 1px; }
  .opt { display: flex; flex-direction: column; align-items: flex-start; gap: 1px; text-align: left; padding: 5px 8px; font-size: 12.5px; border-radius: var(--menu-item-radius); }
  .opt.on { background: var(--accent-bg); color: var(--text); }
  .note { font-size: 11px; }
  .foot { display: flex; align-items: center; justify-content: space-between; gap: 10px; font-size: 11.5px; border-top: 1px solid var(--border); padding-top: 6px; }
  .foot button { padding: 3px 12px; flex: none; }
</style>
