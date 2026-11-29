<script lang="ts">
  // The window's title bar: the mark and the wordmark, then where you are
  // (project › conversation); on the right how many sessions run and wait,
  // whether the daemon runs, then minimise / maximise / close. Its empty part moves the window; a
  // double click maximises or restores it.
  //
  // On macOS the window is not frameless — it keeps its traffic lights, which
  // float over this bar's left end — so the bar makes room for them there and
  // WindowControls draws nothing. In native fullscreen the lights are hidden,
  // so that room is given back.
  import { isMac } from "../../core/platform";
  import { appWindow, inAppWindow } from "../../core/wails";
  import MoaMark from "../../core/ui/MoaMark.svelte";
  import DaemonStatus from "../connection/DaemonStatus.svelte";
  import Breadcrumb from "../tabs/Breadcrumb.svelte";
  import RunStatus from "../tabs/RunStatus.svelte";
  import { titleBarPointerDown } from "./titlebar";
  import WindowControls from "./WindowControls.svelte";

  let fullscreen = $state(false);

  $effect(() => {
    if (!isMac || !inAppWindow()) return;
    // Entering or leaving fullscreen always resizes the page; the state is
    // read after the animation settles.
    let t: ReturnType<typeof setTimeout> | undefined;
    const refresh = async () => { fullscreen = await appWindow.isFullscreen(); };
    const onresize = () => {
      clearTimeout(t);
      t = setTimeout(() => void refresh(), 120);
    };
    void refresh();
    window.addEventListener("resize", onresize);
    return () => {
      clearTimeout(t);
      window.removeEventListener("resize", onresize);
    };
  });
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<header class="titlebar" class:mac={isMac} class:fullscreen onpointerdown={titleBarPointerDown}>
  <span class="brand"><MoaMark size={28} /><span class="word">moa</span></span>
  <Breadcrumb />
  <span class="fill"></span>
  <span class="status"><RunStatus /><DaemonStatus /></span>
  <WindowControls />
</header>

<style>
  .titlebar {
    flex: none; display: flex; align-items: center; gap: 10px; height: 46px; padding-left: calc(var(--shell-pad) + 8px);
    background: var(--titlebar-bg); border-bottom: 1px solid var(--titlebar-border);
    --wails-draggable: drag; user-select: none; min-width: 0;
  }
  /* Room for the traffic lights (the cluster ends about 72px in), and the
     height of the unified toolbar they are centred in (window_unix.go). */
  /* No window buttons on the right either, so the status needs its own gap
     from the window's rounded corner. */
  .titlebar.mac { padding-left: 96px; padding-right: 14px; height: 52px; }
  .titlebar.mac.fullscreen { padding-left: calc(var(--shell-pad) + 8px); }
  .brand { flex: none; display: flex; align-items: center; gap: 8px; }
  .word { font-weight: 700; font-size: 17px; letter-spacing: -0.02em; }
  .fill { flex: 1; align-self: stretch; min-width: 12px; }
  .status { flex: none; display: flex; align-items: center; gap: 6px; }
</style>
