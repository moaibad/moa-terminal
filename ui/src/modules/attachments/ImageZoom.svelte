<script lang="ts">
  // An attached image at full size over the window. A click anywhere or Esc
  // closes it. Its role makes the Browser pane's native view step aside.
  let { src, name, onclose }: { src: string; name: string; onclose: () => void } = $props();
</script>

<svelte:window onkeydown={(e) => e.key === "Escape" && onclose()} />

<!-- svelte-ignore a11y_click_events_have_key_events -->
<div class="backdrop" role="dialog" aria-label={name} tabindex="-1" onclick={onclose}>
  <img {src} alt={name} />
  <div class="name">{name}</div>
</div>

<style>
  .backdrop {
    position: fixed; inset: 0; z-index: 200; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px;
    background: rgba(0, 0, 0, 0.72); cursor: zoom-out; --wails-draggable: no-drag;
  }
  img { max-width: 92vw; max-height: 84vh; object-fit: contain; border-radius: 8px; box-shadow: 0 12px 40px rgba(0, 0, 0, 0.5); }
  .name { font-size: 12px; color: rgba(255, 255, 255, 0.75); }
</style>
