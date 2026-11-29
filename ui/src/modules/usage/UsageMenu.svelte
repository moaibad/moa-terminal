<script lang="ts">
  // A small button that opens every provider's usage. Hovering previews it;
  // a click keeps it open until a click elsewhere or Esc. Its meters can be
  // folded away to the header (remembered), leaving the sidebar room.
  import Icon from "../../core/ui/Icon.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import { config } from "../profiles/store.svelte";
  import { left, summaryWindow, untilReset } from "./format";
  import { usage } from "./store.svelte";
  import UsagePanel from "./UsagePanel.svelte";

  let { compact = false }: { compact?: boolean } = $props();

  const FOLD_KEY = "moa.usageFolded";
  let folded = $state(localStorage.getItem(FOLD_KEY) === "1");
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
      .map((p) => {
        const w = summaryWindow(usage.byProfile[p.id]?.windows);
        return { id: p.id, provider: p.provider, name: p.name, window: w?.name ?? "", pct: w ? left(w) : null, reset: untilReset(w?.resetsAt) };
      }),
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

  function fold() {
    folded = !folded;
    localStorage.setItem(FOLD_KEY, folded ? "1" : "0");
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
    {#if compact}
      <Icon name="gauge" size={16} />
    {:else}
      <!-- Each provider's tightest window stays on screen; hover or click
           opens every window. -->
      <span class="head"><Icon name="gauge" size={14} /> Usage left</span>
      {#each folded ? [] : summary as s (s.id)}
        {@const low = s.pct !== null && s.pct < 20}
        <span class="meter" title={s.name}>
          <ProviderLogo provider={s.provider} size={13} />
          <span class="lines">
            <span class="row">
              <span class="win">{s.window || s.name}</span>
              <span class="pct" class:low>{s.pct === null ? "–" : `${s.pct}%`}{#if s.reset} · {s.reset}{/if}</span>
            </span>
            <span class="track"><span class="fill" class:low style="width:{s.pct ?? 0}%"></span></span>
          </span>
        </span>
      {/each}
    {/if}
  </button>
  {#if !compact}
    <!-- Beside the trigger, not in it: a button can't hold another. -->
    <button class="ghost fold" title={folded ? "Show usage" : "Hide usage"} aria-expanded={!folded} onclick={fold}>
      <Icon name={folded ? "chevron-up" : "chevron-down"} size={13} />
    </button>
  {/if}
  {#if open}
    <div class="pop" style="left:{pos.left}px; bottom:{pos.bottom}px">
      <UsagePanel />
    </div>
  {/if}
</div>

<style>
  .wrap { position: relative; }
  .trigger { display: flex; flex-direction: column; gap: 8px; width: 100%; text-align: left; color: var(--text-2); padding: 6px; }
  .trigger:hover, .trigger.active { background: var(--bg-2); }
  .trigger.compact { width: 28px; height: 28px; padding: 0; justify-content: center; align-items: center; }
  .head { display: flex; align-items: center; gap: 6px; font-size: 12px; padding-right: 22px; }
  .fold { position: absolute; top: 3px; right: 3px; display: flex; padding: 3px; border-radius: 5px; color: var(--text-3); }
  .fold:hover { color: var(--text); background: var(--bg-3); }
  .meter { display: flex; align-items: center; gap: 8px; color: var(--text); }
  .lines { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 4px; }
  .row { display: flex; justify-content: space-between; gap: 8px; font-size: 11.5px; }
  .win { color: var(--text-2); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .pct { color: var(--text-2); font-family: var(--mono); font-size: 11px; white-space: nowrap; }
  .track { display: block; height: 4px; border-radius: 2px; background: var(--bg-3); }
  .fill { display: block; height: 4px; border-radius: 2px; background: var(--usage-bar); }
  .low { color: var(--danger); }
  .fill.low { background: var(--danger); }
  .pop {
    position: fixed; z-index: 50; width: 280px; max-height: calc(100vh - 16px); overflow: auto;
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); padding: 12px;
    box-shadow: var(--pop-shadow);
  }
</style>
