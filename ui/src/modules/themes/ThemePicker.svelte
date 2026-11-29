<script lang="ts">
  // The theme button: a palette icon on the sidebar's rail (compact) or a
  // labelled row. A click opens a dialog with a preview of every theme; a
  // pick applies at once, so the window behind shows it too, and the dialog
  // stays open for comparing.
  import Dialog from "../../core/ui/Dialog.svelte";
  import Icon from "../../core/ui/Icon.svelte";
  import { themes, themeById } from "./registry";
  import ThemePreview from "./ThemePreview.svelte";
  import { pickTheme, theme } from "./store.svelte";

  let { compact = false }: { compact?: boolean } = $props();

  let open = $state(false);
  const current = $derived(themeById(theme.id));
</script>

<button class="ghost trigger" class:compact class:active={open} title={`Theme: ${current?.name ?? ""}`} aria-label="Theme" aria-haspopup="dialog" onclick={() => (open = true)}>
  <Icon name="palette" size={compact ? 16 : 14} />
  {#if !compact}Theme <span class="cur">{current?.name ?? ""}</span>{/if}
</button>

{#if open}
  <Dialog title="Theme" wide onclose={() => (open = false)}>
    <div class="grid" role="radiogroup" aria-label="Themes">
      {#each themes as t (t.id)}
        <button class="card" class:on={t.id === theme.id} role="radio" aria-checked={t.id === theme.id} onclick={() => pickTheme(t.id)}>
          <ThemePreview id={t.id} />
          <span class="label">
            <span class="name">{t.name}</span>
            {#if t.id === theme.id}<Icon name="check" size={13} />{/if}
          </span>
          <span class="desc">{t.description}</span>
        </button>
      {/each}
    </div>
    {#snippet actions()}
      <button class="primary" onclick={() => (open = false)}>Done</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .trigger { display: flex; align-items: center; gap: 6px; width: 100%; text-align: left; color: var(--text-2); padding: 4px 6px; }
  .trigger.active { background: var(--bg-2); color: var(--text); }
  .trigger.compact { width: 32px; height: 32px; padding: 0; justify-content: center; border-radius: 9px; }
  .cur { margin-left: auto; font-size: 11.5px; color: var(--text-3); }

  .grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; padding: 4px 2px 2px; }
  .card {
    display: flex; flex-direction: column; gap: 4px; padding: 6px 6px 8px; text-align: left;
    border: 1px solid var(--border); border-radius: 12px; background: transparent;
  }
  .card:hover { background: var(--bg-2); border-color: var(--border-strong); }
  .card.on { border-color: var(--accent); box-shadow: 0 0 0 1px var(--accent); background: var(--accent-bg); }
  .label { display: flex; align-items: center; justify-content: space-between; padding: 4px 2px 0; color: var(--text); }
  .name { font-weight: 600; }
  .desc { padding: 0 2px; font-size: 11.5px; color: var(--text-3); }
</style>
