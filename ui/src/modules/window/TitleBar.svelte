<script lang="ts">
  // The window's title bar (the window is frameless): the mark and the
  // wordmark, then where you are (project › conversation); on the right how
  // many sessions run and wait, then minimise / maximise / close. Its empty
  // part moves the window; a double click maximises or restores it.
  import MoaMark from "../../core/ui/MoaMark.svelte";
  import Breadcrumb from "../tabs/Breadcrumb.svelte";
  import RunStatus from "../tabs/RunStatus.svelte";
  import { titleBarPointerDown } from "./titlebar";
  import WindowControls from "./WindowControls.svelte";
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<header class="titlebar" onpointerdown={titleBarPointerDown}>
  <span class="brand"><MoaMark size={28} /><span class="word">moa</span></span>
  <Breadcrumb />
  <span class="fill"></span>
  <span class="status"><RunStatus /></span>
  <WindowControls />
</header>

<style>
  .titlebar {
    flex: none; display: flex; align-items: center; gap: 10px; height: 46px; padding-left: calc(var(--shell-pad) + 8px);
    background: var(--titlebar-bg); border-bottom: 1px solid var(--titlebar-border);
    --wails-draggable: drag; user-select: none; min-width: 0;
  }
  .brand { flex: none; display: flex; align-items: center; gap: 8px; }
  .word { font-weight: 700; font-size: 17px; letter-spacing: -0.02em; }
  .fill { flex: 1; align-self: stretch; min-width: 12px; }
  .status { flex: none; display: flex; align-items: center; gap: 6px; }
</style>
