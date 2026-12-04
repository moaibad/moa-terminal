<script lang="ts">
  import { onMount } from "svelte";
  import Icon from "./core/ui/Icon.svelte";
  import Spinner from "./core/ui/Spinner.svelte";
  import { modules } from "./core/modules";
  import { appMod } from "./core/platform";
  import ChatView from "./modules/chat/ChatView.svelte";
  import ChatBar from "./modules/chatbar/ChatBar.svelte";
  import AskCard from "./modules/prompts/AskCard.svelte";
  import { connect, connection } from "./modules/connection/store.svelte";
  import Sidebar from "./modules/layout/Sidebar.svelte";
  import { toggleSidebar } from "./modules/layout/store.svelte";
  import { config, profileById } from "./modules/profiles/store.svelte";
  import { watchPrompts } from "./modules/prompts/store.svelte";
  import ExitedNotice from "./modules/tabs/ExitedNotice.svelte";
  import TabBar from "./modules/tabs/TabBar.svelte";
  import { activeSession, chatSupported, cycleTab, effectiveView as viewShown, setView, tabs, toggleView } from "./modules/tabs/store.svelte";
  import TerminalView from "./modules/terminal/TerminalView.svelte";
  import TitleBar from "./modules/window/TitleBar.svelte";
  import BrowserPane from "./modules/browser/BrowserPane.svelte";
  import FileView from "./modules/files/FileView.svelte";
  import { folderOf, showFile } from "./modules/files/store.svelte";
  import CanvasView from "./modules/canvas/CanvasView.svelte";
  import { boardOf, showBoard } from "./modules/canvas/store.svelte";
  import BranchStrip from "./modules/git/BranchStrip.svelte";
  import { showFolderTab } from "./modules/layout/store.svelte";
  import Resizer from "./modules/browser/Resizer.svelte";
  import { browser, paneOf, togglePane } from "./modules/browser/store.svelte";
  import { terminals } from "./modules/terminal/terminal";

  for (const init of modules) init();
  onMount(() => void connect());

  const session = $derived(activeSession());
  const chatOk = $derived(session ? chatSupported(session) : false);
  // A file opened from the Folder panel takes the work area, over the
  // chat or the terminal, until it is closed or another view is picked.
  const openFile = $derived(session ? folderOf(session.id).file : null);
  // The design board takes it the same way, and the two never both win: the
  // toggles clear each other, and this order is only the tie-break.
  const board = $derived(session ? boardOf(session.id) : null);
  const effectiveView = $derived(
    board?.showing ? "canvas" : openFile?.showing ? "file" : session ? viewShown(session) : "chat",
  );
  let stage = $state<HTMLDivElement>();

  // A terminal is created when its tab is first shown (the daemon replays the
  // screen), so background sessions cost no renderer memory. Structured
  // prompts are watched for every session.
  $effect(() => {
    if (config.snap) terminals.configure(config.snap.terminal);
  });
  $effect(() => {
    for (const s of tabs.sessions) watchPrompts(s.id);
  });
  // Hidden terminals are sized to the area a shown one fills (the stage),
  // so a tab only ever seen in Chat still gets the right PTY size.
  $effect(() => {
    terminals.setFrame(stage ?? null);
  });
  $effect(() => {
    if (session) terminals.ensure(session.id);
  });

  // App shortcuts. Capture phase so the terminal never sees them. The
  // modifier is ⌘ on macOS and Ctrl elsewhere (appMod), except tab cycling:
  // ⌘Tab belongs to the OS, so that one stays on Ctrl everywhere.
  function onkeydown(e: KeyboardEvent) {
    const k = e.key.toLowerCase();
    if (e.ctrlKey && k === "tab") {
      e.preventDefault();
      cycleTab(e.shiftKey ? -1 : 1);
    } else if (appMod(e) && e.shiftKey && k === "b") {
      e.preventDefault();
      toggleSidebar();
    } else if (appMod(e) && e.shiftKey && k === "p" && session) {
      e.preventDefault();
      togglePane(session);
    } else if (appMod(e) && e.shiftKey && k === "m" && session && chatOk) {
      e.preventDefault();
      toggleView(session.id);
    } else if (appMod(e) && e.shiftKey && k === "d" && session) {
      e.preventDefault();
      const on = !boardOf(session.id).showing;
      if (on) showFile(session.id, false);
      showBoard(session.id, on);
    }
  }
</script>

<svelte:window onkeydowncapture={onkeydown} />

<div class="app">
  <TitleBar />
  <div class="main">
    <Sidebar />
    <section class="work moa-panel">
      <TabBar />
      {#if tabs.error}
        <div class="error">{tabs.error} <button class="ghost x" onclick={() => (tabs.error = "")}><Icon name="x" size={12} /></button></div>
      {/if}
      {#if session}
        {#if session.state === "exited"}<ExitedNotice {session} />{/if}
        <!-- Chat: conversation + the chat bar. Terminal: the terminal alone,
             typed into directly. -->
        <div class="split">
        <div class="stage" bind:this={stage}>
          <ChatView sessionId={session.id} visible={effectiveView === "chat"} />
          <TerminalView sessionId={session.id} visible={effectiveView === "terminal"} />
          <FileView sessionId={session.id} visible={effectiveView === "file"} />
          <CanvasView sessionId={session.id} visible={effectiveView === "canvas"} />
          {#if effectiveView === "chat"}
            <!-- What the agent waits on sits right above the chat bar, so it
                 can't scroll out of sight. -->
            <div class="dock">
              <AskCard sessionId={session.id} agentName={profileById(session.profileId)?.name ?? session.provider} onterminal={() => setView(session.id, "terminal")} />
            </div>
            <!-- Git sits on one line over the chat bar: committing what the
                 agent just finished is wanted right there, not a panel away. -->
            {#key session.id}<BranchStrip {session} onopenpanel={() => showFolderTab("git")} />{/key}
            <!-- Keyed: a half-typed message must never carry over to (and be
                 sent in) another tab. Drafts are kept per tab instead. -->
            {#key session.id}<ChatBar {session} />{/key}
          {/if}
        </div>
        {#if paneOf(session.id).open}
          <Resizer />
          {#key session.id}<BrowserPane {session} />{/key}
          <!-- A fullscreen pane leaves the layout; this keeps its place, so
               the chat and the agent's terminal beneath keep their size. -->
          {#if paneOf(session.id).full}<div class="keep" style="width:{browser.panelWidth}px"></div>{/if}
        {/if}
        </div>
      {:else}
        <div class="empty">
          {#if connection.status === "connecting"}
            <Spinner size={30} label="Connecting to the daemon" center />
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
  /* no top padding: the title bar is above */
  .main { flex: 1; display: flex; min-height: 0; padding: 0 var(--shell-pad) var(--shell-pad); gap: var(--shell-gap); }
  /* overflow: the terminal and tab bar must not paint past rounded corners */
  .work { flex: 1; display: flex; flex-direction: column; min-width: 0; background: var(--work-bg); border-width: var(--work-border-width); overflow: hidden; }
  /* relative: a fullscreen Browser pane covers it, below the tab bar */
  .split { position: relative; flex: 1; display: flex; min-height: 0; }
  .keep { flex: none; min-width: 280px; max-width: 75%; }
  .stage { flex: 1; display: flex; flex-direction: column; min-height: 0; min-width: 0; }
  .dock { flex: none; width: 100%; max-width: 888px; margin: 0 auto; padding: 0 14px; max-height: 50vh; overflow: auto; }
  .dock:empty { display: none; }
  .empty { flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; color: var(--text-2); }
  .title { font-size: 15px; font-weight: 600; color: var(--text); }
  .error { margin: 8px 14px 0; padding: 6px 10px; border-radius: var(--radius); background: var(--danger-bg); color: var(--danger); display: flex; justify-content: space-between; align-items: center; }
  .x { display: flex; align-items: center; justify-content: center; padding: 2px 4px; color: var(--danger); }
</style>
