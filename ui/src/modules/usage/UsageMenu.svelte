<script lang="ts">
  // A small button that opens every provider's usage. Hovering previews it;
  // a click keeps it open until a click elsewhere or Esc.
  import Icon from "../../core/ui/Icon.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import { config } from "../profiles/store.svelte";
  import { tightest } from "./format";
  import { usage } from "./store.svelte";
  import UsagePanel from "./UsagePanel.svelte";

  let { compact = false }: { compact?: boolean } = $props();

  let pinned = $state(false);
  let hovering = $state(false);
  let root = $state<HTMLDivElement>();
  let trigger = $state<HTMLButtonElement>();
  let pos = $state({ left: 0, bottom: 0 });
  let leaveTimer: ReturnType<typeof setTimeout> | undefined;

  const open = $derived(pinned || hovering);
  const summary = $derived(
    (config.snap?.profiles ?? [])
      .filter((p) => p.capabilities.usage)
      .map((p) => ({ id: p.id, provider: p.provider, name: p.name, pct: tightest(usage.byProfile[p.id]?.windows) })),
  );

  // The panel is fixed-positioned beside the sidebar, so the sidebar's
  // scrolling and narrow width never clip it.
  function place() {
    if (!trigger) return;
    const r = trigger.getBoundingClientRect();
    const side = trigger.closest("aside, nav")?.getBoundingClientRect();
    pos = { left: (side?.right ?? r.right) + 6, bottom: Math.max(8, window.innerHeight - r.bottom) };
  }

  function enter() {
    clearTimeout(leaveTimer);
    place();
    hovering = true;
  }
  function leave() {
    clearTimeout(leaveTimer);
    leaveTimer = setTimeout(() => (hovering = false), 180);
  }
  function toggle() {
    place();
    pinned = !pinned;
    if (!pinned) hovering = false;
  }

  function onwindowclick(e: MouseEvent) {
    if (pinned && root && !root.contains(e.target as Node)) {
      pinned = false;
      hovering = false;
    }
  }
  function onwindowkey(e: KeyboardEvent) {
    if (e.key === "Escape" && open) {
      pinned = false;
      hovering = false;
    }
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={onwindowkey} onresize={() => open && place()} />

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="wrap" bind:this={root} onmouseenter={enter} onmouseleave={leave}>
  <button bind:this={trigger} class="ghost trigger" class:compact class:active={pinned} title={compact ? "Usage" : undefined} aria-expanded={open} onclick={toggle}>
    <Icon name="gauge" size={compact ? 16 : 14} />
    {#if !compact}
      <span>Usage</span>
      <span class="sum">
        {#each summary as s, i (s.id)}
          {#if i > 0}<span class="sep">·</span>{/if}
          <span class="one" title={s.name} class:low={s.pct !== null && s.pct < 20}><ProviderLogo provider={s.provider} size={11} />{s.pct === null ? "–" : `${s.pct}%`}</span>
        {/each}
      </span>
    {/if}
  </button>
  {#if open}
    <div class="pop" style="left:{pos.left}px; bottom:{pos.bottom}px">
      <UsagePanel />
    </div>
  {/if}
</div>

<style>
  .wrap { position: relative; }
  .trigger { display: flex; align-items: center; gap: 6px; width: 100%; text-align: left; color: var(--text-2); padding: 4px 6px; }
  .trigger.active { background: var(--bg-2); color: var(--text); }
  .trigger.compact { width: 28px; height: 28px; padding: 0; justify-content: center; }
  .sum { margin-left: auto; display: flex; gap: 4px; font-size: 11.5px; }
  .sep { color: var(--text-3); }
  .one { display: inline-flex; align-items: center; gap: 3px; color: var(--text-2); }
  .low { color: var(--danger) !important; }
  .pop {
    position: fixed; z-index: 50; width: 280px; max-height: calc(100vh - 16px); overflow: auto;
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--border-strong); border-radius: 10px; padding: 12px;
    box-shadow: var(--pop-shadow);
  }
</style>
