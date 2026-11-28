<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import { openURL } from "../../core/wails";
  import AskCard from "../prompts/AskCard.svelte";
  import { askKind } from "../prompts/store.svelte";
  import Message from "./Message.svelte";
  import { chats, subscribeChat } from "./store.svelte";

  let { sessionId, visible, agentName, onterminal }: {
    sessionId: string;
    visible: boolean;
    agentName: string;
    onterminal: () => void;
  } = $props();
  let scroller = $state<HTMLDivElement>();
  let pinned = $state(true); // follow new output unless the user scrolled up

  const chat = $derived(chats[sessionId]);
  const lastAssistant = $derived.by(() => {
    const ms = chat?.messages ?? [];
    for (let i = ms.length - 1; i >= 0; i--) if (ms[i].role === "assistant") return ms[i].id;
    return "";
  });

  $effect(() => {
    if (visible) void subscribeChat(sessionId);
  });

  // Keep the view at the bottom while pinned, whenever messages change.
  $effect(() => {
    void chat?.messages.length;
    void chat?.messages[chat.messages.length - 1];
    void askKind(sessionId);
    if (pinned && scroller) queueMicrotask(() => scroller && (scroller.scrollTop = scroller.scrollHeight));
  });

  function onscroll() {
    if (!scroller) return;
    pinned = scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight < 40;
  }

  function toBottom() {
    pinned = true;
    if (scroller) scroller.scrollTop = scroller.scrollHeight;
  }

  // Links open in the browser; code blocks get a copy button.
  function onclick(e: MouseEvent) {
    const t = e.target as HTMLElement;
    const a = t.closest("a");
    if (a?.href) {
      e.preventDefault();
      openURL(a.href);
      return;
    }
    if (t.matches("button[data-copy]")) {
      const code = t.closest(".code")?.querySelector("code")?.textContent ?? "";
      void navigator.clipboard.writeText(code);
      t.textContent = "Copied";
      setTimeout(() => (t.textContent = "Copy"), 1200);
    }
  }
</script>

<div class="wrap" class:hidden={!visible}>
  <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
  <div class="scroll" bind:this={scroller} {onscroll} {onclick}>
    <div class="col">
      {#if chat?.error}
        <div class="faint center">{chat.error}</div>
      {:else if !chat || (!chat.ready && chat.messages.length === 0)}
        <div class="faint center"><Icon name="loader" size={14} spin /> Preparing the conversation…</div>
      {:else if chat.messages.length === 0 && !askKind(sessionId)}
        <div class="faint center">Type a message below to start.</div>
      {/if}
      {#each chat?.messages ?? [] as m (m.id)}
        <Message message={m} openLastEdit={m.id === lastAssistant} />
      {/each}
      <AskCard {sessionId} {agentName} {onterminal} />
      {#if chat?.busy && !askKind(sessionId)}
        <div class="faint busy"><Icon name="loader" size={13} spin /> Working…</div>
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
  .busy { font-size: 12px; }
  .bottom { position: absolute; bottom: 10px; left: 50%; transform: translateX(-50%); background: var(--bg-2); font-size: 12px; }
</style>
