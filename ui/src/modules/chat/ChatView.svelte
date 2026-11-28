<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import { openURL } from "../../core/wails";
  import { askKind } from "../prompts/store.svelte";
  import { tabs } from "../tabs/store.svelte";
  import { activityLine, DEBOUNCE_MS, track, type BusyTrack } from "./activity";
  import Message from "./Message.svelte";
  import { asMessage } from "./pending";
  import { chats, subscribeChat } from "./store.svelte";

  let { sessionId, visible }: { sessionId: string; visible: boolean } = $props();
  let scroller = $state<HTMLDivElement>();
  // One view serves every tab, so following new output ("pinned", unless
  // the user scrolled up) and the scroll position are kept per session.
  const pins = $state<Record<string, boolean>>({});
  const offsets = new Map<string, number>();
  const pinned = $derived(pins[sessionId] ?? true);

  const chat = $derived(chats[sessionId]);
  const lastAssistant = $derived.by(() => {
    const ms = chat?.messages ?? [];
    for (let i = ms.length - 1; i >= 0; i--) if (ms[i].role === "assistant") return ms[i].id;
    return "";
  });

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
  const activity = $derived(showActivity && chat ? activityLine(chat.messages, tracks[sessionId], now) : null);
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

  // Keep the view at the bottom while pinned, whenever messages change, the
  // tab changes or the view is shown again. Not while hidden: a
  // display:none element can't scroll and loses its position, so coming
  // back from Terminal must scroll again.
  $effect(() => {
    void chat?.messages.length;
    void chat?.pending.length;
    void chat?.messages[chat.messages.length - 1];
    const id = sessionId;
    if (!visible || !scroller) return;
    const follow = pinned;
    queueMicrotask(() => {
      if (!scroller || id !== sessionId) return;
      scroller.scrollTop = follow ? scroller.scrollHeight : (offsets.get(id) ?? scroller.scrollHeight);
    });
  });

  function onscroll() {
    if (!scroller || !visible) return;
    pins[sessionId] = scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight < 40;
    offsets.set(sessionId, scroller.scrollTop);
  }

  function toBottom() {
    pins[sessionId] = true;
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
  <div class="scroll" bind:this={scroller} {onscroll} {onclick} {onkeydown}>
    <div class="col">
      {#if chat?.error}
        <div class="faint center">{chat.error}</div>
      {:else if !chat || (!chat.ready && chat.messages.length === 0)}
        <div class="faint center"><Icon name="loader" size={14} spin /> Preparing the conversation…</div>
      {:else if chat.messages.length === 0 && !chat.pending.length && !activity && !askKind(sessionId)}
        <div class="faint center">Type a message below to start.</div>
      {/if}
      {#each chat?.messages ?? [] as m (m.id)}
        <Message message={m} openLastEdit={m.id === lastAssistant} />
      {/each}
      {#each chat?.pending ?? [] as p (p.key)}
        <div class="pending" title="Sent; the agent's transcript shows it soon"><Message message={asMessage(p)} openLastEdit={false} /></div>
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
  .bottom { position: absolute; bottom: 10px; left: 50%; transform: translateX(-50%); background: var(--bg-2); font-size: 12px; }
  .pending { opacity: 0.6; }
</style>
