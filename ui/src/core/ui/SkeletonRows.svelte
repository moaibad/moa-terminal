<script lang="ts">
  // Placeholder rows while a list loads, shaped like history rows (logo,
  // title, time), so the list doesn't jump when the real rows arrive.
  let { rows = 3, label = "Loading" }: { rows?: number; label?: string } = $props();
  const widths = ["68%", "52%", "74%", "46%", "60%", "56%"];
</script>

<div class="sk" role="status" aria-label={label}>
  {#each Array.from({ length: rows }, (_, i) => i) as i (i)}
    <div class="row">
      <span class="logo"></span>
      <span class="title" style="width: {widths[i % widths.length]}"></span>
      <span class="fill"></span>
      <span class="when"></span>
    </div>
  {/each}
</div>

<style>
  .sk { display: flex; flex-direction: column; gap: 11px; padding: 7px 4px; }
  .row { display: flex; align-items: center; gap: 8px; }
  .logo, .title, .when { border-radius: 4px; background: var(--bg-3); animation: pulse 1.4s ease-in-out infinite; }
  .logo { width: 12px; height: 12px; flex: none; }
  .title { height: 8px; }
  .when { width: 18px; height: 7px; flex: none; opacity: 0.6; }
  .fill { flex: 1; }
  @keyframes pulse { 50% { opacity: 0.45; } }
</style>
