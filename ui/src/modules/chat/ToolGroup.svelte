<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import BlockView from "./BlockView.svelte";
  import { groupTitle, type ToolsSegment } from "./turns";

  // A run of tool calls as one row. Folded, it still shows what needs
  // attention: a failed call, and the turn's last edit when that is open.
  let { seg, sessionId = "", openKey = "" }: { seg: ToolsSegment; sessionId?: string; openKey?: string } = $props();
  let open = $state(false);
  const running = $derived(seg.tools.find((t) => t.status === "running"));
  const errors = $derived(seg.tools.filter((t) => t.status === "error").length);
  const last = $derived(running ?? seg.tools[seg.tools.length - 1]);
  const pinned = $derived(seg.items.filter((s) => s.block.tool && (s.block.tool.status === "error" || s.key === openKey)));
</script>

<div class="group">
  <button class="head ghost" onclick={() => (open = !open)}>
    {#if running}
      <Icon name="loader" size={13} spin />
    {:else if errors}
      <Icon name="alert" size={13} />
    {:else}
      <Icon name="check" size={13} />
    {/if}
    <span class="title">{groupTitle(seg.tools)}{errors ? ` · ${errors} failed` : ""}</span>
    {#if !open && last}<span class="last faint">{last.title || last.name}</span>{/if}
    <Icon name={open ? "chevron-down" : "chevron-right"} size={13} />
  </button>
</div>
<div class="items" class:open>
  {#each open ? seg.items : pinned as s (s.key)}
    <BlockView block={s.block} {sessionId} open={s.key === openKey} />
  {/each}
</div>

<style>
  .group { border: 1px solid var(--border); border-radius: var(--radius); margin: 4px 0 0; }
  .head { width: 100%; display: flex; align-items: center; gap: 7px; border: 0; padding: 5px 8px; color: var(--text-2); text-align: left; min-width: 0; }
  .title { flex: none; }
  .last { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 12px; }
  .items { display: flex; flex-direction: column; margin-bottom: 4px; }
  .items.open { border-left: 2px solid var(--border); padding-left: 10px; margin-left: 8px; }
</style>
