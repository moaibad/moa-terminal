<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";
  import { openURL } from "../../core/wails";
  import { projectById } from "../profiles/store.svelte";
  import { askKind } from "../prompts/store.svelte";
  import { tabs } from "../tabs/store.svelte";
  import { activityLine, DEBOUNCE_MS, track, type BusyTrack } from "./activity";
  import Message from "./Message.svelte";
  import Turn from "./Turn.svelte";
  import { nowLabel } from "./toolline";
  import { chatItems } from "./turns";
  import { handBack } from "../chatbar/handback.svelte";
  import { asMessage, unseen, type Pending } from "./pending";
  import { chats, dropPending, retryPending, subscribeChat } from "./store.svelte";

  let { sessionId, visible }: { sessionId: string; visible: boolean } = $props();
  let scroller = $state<HTMLDivElement>();
  // One view serves every tab, so following new output ("pinned", unless
  // the user scrolled up) and the scroll position are kept per session.
  const pins = $state<Record<string, boolean>>({});
  const offsets = new Map<string, number>();
  const pinned = $derived(pins[sessionId] ?? true);
  // A turn lands in one piece — the agents write their transcript a whole
  // block at a time — so the view used to teleport under it. A short way is
  // glided instead, which reads as the text moving up rather than jumping;
  // a long one still goes at once, since a glide across a whole screen
  // would still be running when the next block lands.
  const GLIDE_MAX = 600;
  // The glide is this view's own scrolling, not the user's, and it passes
  // through the middle on its way down: -1 means nothing of ours is moving.
  let settleTo = -1;
  let settleTimer: ReturnType<typeof setTimeout> | undefined;

  function calm(): boolean {
    return typeof matchMedia === "function" && matchMedia("(prefers-reduced-motion: reduce)").matches;
  }

  /** Ends our own glide, so what happens next is read as the user's. */
  function taken() {
    clearTimeout(settleTimer);
    settleTo = -1;
  }

  function follow(el: HTMLDivElement) {
    const top = el.scrollHeight - el.clientHeight;
    const gap = top - el.scrollTop;
    if (gap < 2) return;
    if (gap > GLIDE_MAX || calm()) {
      taken();
      el.scrollTop = top;
      return;
    }
    settleTo = top;
    clearTimeout(settleTimer);
    // A scroll of the user's cancels the animation, which then never
    // arrives and would leave the view following for good.
    settleTimer = setTimeout(taken, 600);
    el.scrollTo({ top, behavior: "smooth" });
  }

  const chat = $derived(chats[sessionId]);
  const items = $derived(chatItems(chat?.messages ?? []));

  $effect(() => {
    if (visible) void subscribeChat(sessionId);
  });

  // Busy history per tab, for the activity line's timer. Every tab is
  // tracked, so switching to a busy one doesn't restart its clock.
  const tracks: Record<string, BusyTrack> = {};
  let now = $state(Date.now());
  $effect(() => {
    const t = Date.now();
    for (const [id, c] of Object.entries(chats)) {
      const opened = Date.parse(tabs.sessions.find((s) => s.id === id)?.createdAt ?? "");
      tracks[id] = track(tracks[id], c.busy, t, Number.isFinite(opened) ? opened : 0);
    }
    for (const id of Object.keys(tracks)) if (!chats[id]) delete tracks[id];
    now = t;
  });
  // Shown only once the transcript is loaded, never next to "Preparing".
  const showActivity = $derived(!!chat?.ready && !chat.error && chat.busy && !askKind(sessionId));
  // A path inside the session's folder reads relative to it.
  const dir = $derived.by(() => {
    const s = tabs.sessions.find((x) => x.id === sessionId);
    return s ? (projectById(s.projectId)?.dir ?? "") : "";
  });
  const activity = $derived(showActivity && chat ? activityLine(chat.messages, tracks[sessionId], now, (t) => nowLabel(t, dir)) : null);
  // The clock ticks only while someone can see it; the first tick lands
  // just after the debounce so a real turn shows without waiting a second.
  $effect(() => {
    if (!visible || !showActivity) return;
    const tick = () => (now = Date.now());
    const first = setTimeout(tick, DEBOUNCE_MS + 20);
    const every = setInterval(tick, 1000);
    return () => {
      clearTimeout(first);
      clearInterval(every);
    };
  });

  // Pending messages need the clock too: one the agent never showed offers
  // Retry/Edit once it has waited long enough.
  $effect(() => {
    if (!visible || !chat?.pending.length) return;
    const every = setInterval(() => (now = Date.now()), 5000);
    return () => clearInterval(every);
  });

  function editPending(p: Pending) {
    dropPending(sessionId, p.key);
    handBack(sessionId, p.payload);
  }

  // Putting a tab back where it was left is its own job, and happens only
  // when the tab or the view's visibility changed. It used to share an
  // effect with following new output, so every update wrote scrollTop back
  // to the stored offset — against the hand of anyone reading further up.
  // Not while hidden: a display:none element can't scroll and loses its
  // position, so coming back from Terminal must scroll again.
  $effect(() => {
    const id = sessionId;
    const el = scroller;
    if (!visible || !el) return;
    // Read after the DOM settles, so scrollHeight is this tab's own.
    queueMicrotask(() => {
      if (scroller !== el || id !== sessionId) return;
      taken();
      el.scrollTop = (pins[id] ?? true) ? el.scrollHeight : (offsets.get(id) ?? el.scrollHeight);
    });
  });

  // Keep the newest output in view, but only while pinned: a conversation
  // the user scrolled up in is never pulled back by an update.
  $effect(() => {
    void chat?.messages.length;
    void chat?.pending.length;
    void chat?.messages[chat.messages.length - 1];
    const id = sessionId;
    const el = scroller;
    if (!visible || !el) return;
    queueMicrotask(() => {
      if (scroller !== el || id !== sessionId || !(pins[id] ?? true)) return;
      follow(el);
    });
  });

  function onscroll() {
    if (!scroller || !visible) return;
    offsets.set(sessionId, scroller.scrollTop);
    // Our own glide is on its way to the bottom, so the distance it is
    // still short by says nothing about whether the user left it.
    if (settleTo >= 0) {
      if (Math.abs(scroller.scrollTop - settleTo) < 2) taken();
      return;
    }
    pins[sessionId] = scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight < 40;
  }

  function toBottom() {
    pins[sessionId] = true;
    taken();
    if (scroller) scroller.scrollTop = scroller.scrollHeight;
  }

  function copyCode(t: HTMLElement) {
    const code = t.closest(".code")?.querySelector("code")?.textContent ?? "";
    void navigator.clipboard.writeText(code);
    t.textContent = "Copied";
    setTimeout(() => (t.textContent = "Copy"), 1200);
  }

  // Links open in the browser; code blocks get a copy control (a span: the
  // sanitizer allows no buttons in agent output).
  function onclick(e: MouseEvent) {
    const t = e.target as HTMLElement;
    const a = t.closest("a");
    if (a?.href) {
      e.preventDefault();
      openURL(a.href);
      return;
    }
    const copy = t.closest<HTMLElement>("[data-copy]");
    if (copy) copyCode(copy);
  }

  function onkeydown(e: KeyboardEvent) {
    const t = e.target as HTMLElement;
    if ((e.key === "Enter" || e.key === " ") && t.matches("[data-copy]")) {
      e.preventDefault();
      copyCode(t);
    }
  }
</script>

<div class="wrap" class:hidden={!visible}>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="scroll" bind:this={scroller} {onscroll} onwheel={taken} ontouchstart={taken} {onclick} {onkeydown}>
    <div class="col">
      {#if chat?.error}
        <div class="faint center">{chat.error}</div>
      {:else if !chat || (!chat.ready && chat.messages.length === 0)}
        <Spinner size={28} label="Preparing the conversation" center />
      {:else if chat.messages.length === 0 && !chat.pending.length && !activity && !askKind(sessionId)}
        <div class="faint center">Type a message below to start.</div>
      {/if}
      {#each items as it (it.key)}
        {#if it.kind === "turn"}
          <Turn messages={it.messages} {sessionId} />
        {:else}
          <Message message={it.message} {sessionId} />
        {/if}
      {/each}
      {#each chat?.pending ?? [] as p (p.key)}
        {@const stale = unseen(p, chat?.busy ?? false, now)}
        <div class="pending">
          <div class="sent" title="Sent; the agent's transcript shows it soon"><Message message={asMessage(p)} /></div>
          {#if stale || p.error || p.retrying}
            <div class="unseen">
              {#if p.retrying}
                <Icon name="loader" size={12} spin /> Sending again…
              {:else}
                <Icon name="alert" size={12} />
                <span class="why">{p.error || "The agent hasn't shown this message. It may not have arrived: check the terminal before sending it again."}</span>
                <button class="ghost" onclick={() => retryPending(sessionId, p.key)}><Icon name="refresh" size={12} /> Retry</button>
                <button class="ghost" onclick={() => editPending(p)}><Icon name="pencil" size={12} /> Edit</button>
              {/if}
            </div>
          {/if}
        </div>
      {/each}
      {#if activity}
        <div class="faint busy" title={activity.label}>
          <Icon name="loader" size={13} spin /><span class="what">{activity.label}</span><span class="time">· {activity.elapsed}</span>
        </div>
      {/if}
    </div>
  </div>
  {#if !pinned}
    <button class="bottom" onclick={toBottom}><Icon name="arrow-down" size={13} /> Latest</button>
  {/if}
</div>

<style>
  .wrap { flex: 1; min-height: 0; position: relative; display: flex; }
  .hidden { display: none; }
  .scroll { flex: 1; overflow: auto; }
  .col { max-width: 860px; margin: 0 auto; padding: 16px 18px 24px; display: flex; flex-direction: column; gap: 12px; }
  .center { text-align: center; margin-top: 40px; }
  .busy { font-size: 12px; display: flex; align-items: center; gap: 6px; min-width: 0; }
  .what { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .time { flex: none; font-variant-numeric: tabular-nums; }
  /* It floats over the conversation, whatever color sits behind it (a code
     block, a bright image): a popover's solid surface, border and shadow,
     not a flat button that blended in. */
  .bottom {
    position: absolute; bottom: 12px; left: 50%; transform: translateX(-50%); z-index: 5;
    display: flex; align-items: center; gap: 5px; padding: 5px 12px; border-radius: 999px;
    font-size: 12px; font-weight: 600; color: var(--text);
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); box-shadow: var(--pop-shadow);
  }
  /* Not a --bg-* color: in Glass those are see-through. */
  .bottom:hover { background: var(--pop-bg); filter: brightness(1.25); }
  .pending .sent { opacity: 0.6; }
  .unseen { display: flex; align-items: center; justify-content: flex-end; gap: 6px; font-size: 12px; color: var(--text-2); margin-top: 4px; flex-wrap: wrap; }
  .unseen .why { min-width: 0; }
  .unseen button { font-size: 12px; padding: 2px 8px; display: flex; align-items: center; gap: 4px; }
</style>
