<script lang="ts">
  // The rail's settings button: open the config folder, reload the config,
  // the Discord presence.
  import Icon from "../../core/ui/Icon.svelte";
  import DiscordDialog from "../discord/DiscordDialog.svelte";
  import { openConfigFolder } from "../../core/wails";
  import { config, loadConfig } from "../profiles/store.svelte";

  let open = $state(false);
  let discordOpen = $state(false);
  let root = $state<HTMLDivElement>();

  function run(fn: () => unknown) {
    open = false;
    void fn();
  }

  function onwindowclick(e: MouseEvent) {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === "Escape" && (open = false)} />

<div class="wrap" bind:this={root}>
  <button class="ghost trigger" class:active={open} title="Settings" aria-label="Settings" aria-expanded={open} aria-haspopup="menu" onclick={() => (open = !open)}>
    <Icon name="settings" size={16} spin={config.loading} />
  </button>
  {#if open}
    <div class="menu moa-pop" role="menu">
      <button class="ghost opt" role="menuitem" onclick={() => run(openConfigFolder)}><Icon name="folder" size={14} /> Open config folder</button>
      <button class="ghost opt" role="menuitem" onclick={() => run(loadConfig)} disabled={config.loading}><Icon name="refresh" size={14} /> Reload config</button>
      <button class="ghost opt" role="menuitem" onclick={() => run(() => (discordOpen = true))}><Icon name="gamepad" size={14} /> Discord presence…</button>
    </div>
  {/if}
</div>

{#if discordOpen}<DiscordDialog onclose={() => (discordOpen = false)} />{/if}

<style>
  .wrap { position: relative; }
  .trigger { width: 32px; height: 32px; padding: 0; display: flex; align-items: center; justify-content: center; border-radius: 9px; color: var(--text-2); }
  .trigger.active { background: var(--bg-2); color: var(--text); }
  .menu {
    position: absolute; z-index: 30; left: calc(100% + 8px); bottom: 0; width: 190px; display: flex; flex-direction: column; gap: 2px;
    padding: var(--menu-pad); border: 1px solid var(--pop-border); border-radius: var(--pop-radius);
  }
  .opt { display: flex; align-items: center; gap: 8px; padding: 6px 8px; text-align: left; color: var(--text); border-radius: var(--menu-item-radius); }
</style>
