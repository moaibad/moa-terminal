<script lang="ts">
  // moa's loading state, used wherever something is on its way instead of a
  // bare "Loading…": a faint track with a gradient arc running round it, and
  // an optional label with a light sweeping across. `center` fills its box
  // and stacks the label under the ring (a panel or dialog still loading).
  let { size = 18, label = "", center = false }: { size?: number; label?: string; center?: boolean } = $props();
  const thick = $derived(Math.max(2, Math.round(size / 9)));
</script>

<span class="spinner" class:center role="status" aria-label={label || "Loading"}>
  <span class="wheel" style="--s:{size}px; --t:{thick}px"><span class="arc"></span></span>
  {#if label}<span class="label">{label}</span>{/if}
</span>

<style>
  .spinner { display: inline-flex; align-items: center; gap: 8px; font-size: 12px; vertical-align: middle; }
  .center { display: flex; flex-direction: column; justify-content: center; gap: 12px; flex: 1; width: 100%; padding: 28px 12px; font-size: 12.5px; }
  .wheel { position: relative; flex: none; width: var(--s); height: var(--s); border-radius: 50%; box-shadow: inset 0 0 0 var(--t) var(--bg-3); }
  /* The arc: a conic gradient cut to a ring, fading in towards its head. */
  .arc {
    position: absolute; inset: 0; border-radius: 50%;
    background: conic-gradient(from 0deg, transparent 0deg, color-mix(in srgb, var(--accent) 10%, transparent) 70deg, var(--accent) 320deg, transparent 321deg);
    -webkit-mask: radial-gradient(farthest-side, transparent calc(100% - var(--t)), #000 calc(100% - var(--t) + 0.5px));
    mask: radial-gradient(farthest-side, transparent calc(100% - var(--t)), #000 calc(100% - var(--t) + 0.5px));
    animation: moa-spinner 0.8s linear infinite;
  }
  .label {
    background: linear-gradient(90deg, var(--text-3) 0%, var(--text-3) 35%, var(--text) 50%, var(--text-3) 65%, var(--text-3) 100%);
    background-size: 250% 100%;
    -webkit-background-clip: text; background-clip: text; color: transparent;
    animation: moa-shimmer 1.8s ease-in-out infinite;
  }
  @keyframes moa-spinner { to { transform: rotate(360deg); } }
  @keyframes moa-shimmer { from { background-position: 100% 0; } to { background-position: -150% 0; } }
  @media (prefers-reduced-motion: reduce) {
    .arc { animation-duration: 2.4s; }
    .label { animation: none; color: var(--text-3); }
  }
</style>
