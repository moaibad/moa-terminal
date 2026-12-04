<script lang="ts">
  // The tab bar's way into the board, beside the Browser's. It is a view of
  // the work area rather than a pane, so picking it leaves whatever else had
  // the work area; the ViewToggle does the same in reverse.
  import Icon from "../../core/ui/Icon.svelte";
  import { modLabel } from "../../core/platform";
  import { activeSession } from "../tabs/store.svelte";
  import { boardOf, showBoard } from "./store.svelte";
  import { showFile } from "../files/store.svelte";

  const s = $derived(activeSession());
  const b = $derived(s ? boardOf(s.id) : null);

  function toggle(id: string) {
    const on = !boardOf(id).showing;
    if (on) showFile(id, false);
    showBoard(id, on);
  }
</script>

{#if s && b}
  <button
    class="ghost tb"
    class:on={b.showing}
    title={`Canvas (${modLabel}Shift+D)`}
    aria-pressed={b.showing}
    onclick={() => toggle(s.id)}
  >
    <Icon name="palette" size={14} /> Canvas
  </button>
{/if}
