<script lang="ts">
  import { onMount } from "svelte";
  import Icon from "./core/ui/Icon.svelte";
  import { modules } from "./core/modules";
  import ChatView from "./modules/chat/ChatView.svelte";
  import ChatBar from "./modules/chatbar/ChatBar.svelte";
  import AskCard from "./modules/prompts/AskCard.svelte";
  import ConnectionBanner from "./modules/connection/ConnectionBanner.svelte";
  import { connect, connection } from "./modules/connection/store.svelte";
  import Sidebar from "./modules/layout/Sidebar.svelte";
  import SidebarRail from "./modules/layout/SidebarRail.svelte";
  import { layout, toggleSidebar } from "./modules/layout/store.svelte";
  import { config, profileById } from "./modules/profiles/store.svelte";
  import { watchPrompts } from "./modules/prompts/store.svelte";
  import ExitedNotice from "./modules/tabs/ExitedNotice.svelte";
  import TabBar from "./modules/tabs/TabBar.svelte";
  import { activeSession, cycleTab, setView, tabs, toggleView, viewOf } from "./modules/tabs/store.svelte";
  import TerminalView from "./modules/terminal/TerminalView.svelte";
  import { terminals } from "./modules/terminal/terminal";

  for (const init of modules) init();
  onMount(() => void connect());

  const session = $derived(activeSession());
  const view = $derived(session ? viewOf(session.id) : "chat");
  const chatOk = $derived(session ? (profileById(session.profileId)?.capabilities.transcript ?? false) : false);
  const effectiveView = $derived(chatOk ? view : "terminal");

  // A terminal is created when its tab is first shown (the daemon replays the
  // screen), so background sessions cost no renderer memory. Structured
  // prompts are watched for every session.
  $effect(() => {
    if (config.snap) terminals.configure(config.snap.terminal);
    for (const s of tabs.sessions) watchPrompts(s.id);
  });
  $effect(() => {
    if (session) terminals.ensure(session.id);
  });

  // App shortcuts. Capture phase so the terminal never sees them.
  function onkeydown(e: KeyboardEvent) {
    const k = e.key.toLowerCase();
    if (e.ctrlKey && k === "tab") {
      e.preventDefault();
      cycleTab(e.shiftKey ? -1 : 1);
    } else if (e.ctrlKey && e.shiftKey && k === "b") {
      e.preventDefault();
      toggleSidebar();
    } else if (e.ctrlKey && e.shiftKey && k === "m" && session) {
      e.preventDefault();
      toggleView(session.id);
    }
  }
</script>

<svelte:window onkeydowncapture={onkeydown} />

<div class="app">
  <ConnectionBanner />
  <div class="main">
    {#if layout.sidebarCollapsed}<SidebarRail />{:else}<Sidebar />{/if}
    <section class="work">
      <TabBar />
      {#if tabs.error}
        <div class="error">{tabs.error} <button class="ghost x" onclick={() => (tabs.error = "")}><Icon name="x" size={12} /></button></div>
      {/if}
      {#if session}
        {#if session.state === "exited"}<ExitedNotice {session} />{/if}
        <!-- Chat: conversation + the chat bar. Terminal: the terminal alone,
             typed into directly. -->
        <ChatView sessionId={session.id} visible={effectiveView === "chat"} />
        <TerminalView sessionId={session.id} visible={effectiveView === "terminal"} />
        {#if effectiveView === "chat"}
          <!-- What the agent waits on sits right above the chat bar, so it
               can't scroll out of sight. -->
          <div class="dock">
            <AskCard sessionId={session.id} agentName={profileById(session.profileId)?.name ?? session.provider} onterminal={() => setView(session.id, "terminal")} />
          </div>
          <ChatBar {session} />
        {/if}
      {:else}
        <div class="empty">
          {#if connection.status === "connecting"}
            <Icon name="loader" spin /> Connecting to the daemon…
          {:else}
            <div class="title">No sessions yet</div>
            <div class="faint">Pick a project in the sidebar, then click <b>New</b> or a past conversation.</div>
          {/if}
        </div>
      {/if}
    </section>
  </div>
</div>

<style>
  .app { display: flex; flex-direction: column; height: 100%; }
  .main { flex: 1; display: flex; min-height: 0; }
  .work { flex: 1; display: flex; flex-direction: column; min-width: 0; }
  .dock { flex: none; width: 100%; max-width: 888px; margin: 0 auto; padding: 0 14px; max-height: 50vh; overflow: auto; }
  .dock:empty { display: none; }
  .empty { flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; color: var(--text-2); }
  .title { font-size: 15px; font-weight: 600; color: var(--text); }
  .error { margin: 8px 14px 0; padding: 6px 10px; border-radius: var(--radius); background: var(--danger-bg); color: var(--danger); display: flex; justify-content: space-between; align-items: center; }
  .x { padding: 0 4px; color: var(--danger); }
</style>
