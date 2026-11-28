<script lang="ts">
  // moa's mark: the pixel head from the owner's manto-nih portfolio, in
  // grays. The same pixels as build/appicon.png and the Windows icon; the
  // outline stays transparent so the mark sits on any theme's background.
  let { size = 20 }: { size?: number } = $props();

  const rows = [
    ".....KKKKKK.....",
    "....KHHHHHHK....",
    "...KHHHLHHHHK...",
    "..KHHHLLHHLHHK..",
    ".KHHHHHHHHHHHHK.",
    ".KHHHHHDHHHHHHK.",
    ".KDHHHESSEHHHDK.",
    ".KDHHESSSSEHHDK.",
    ".KDHESSSSSSEHDK.",
    ".KCSHSSSSSSHSCK.",
    ".KCSYYSSSSYYSCK.",
    "..KSSSSSSSSSSK..",
    "...KSSSMMSSSK...",
    "....KSSSSSSK....",
    ".....KKKKKK.....",
  ];
  const fill: Record<string, string> = {
    H: "#5f6574", L: "#c9ced8", D: "#30343e", E: "#3b404c", S: "#eef0f4",
    C: "#bcc0c9", Y: "#0b0d12", M: "#8a8f9b",
  };

  // One rect per run of equal pixels in a row keeps the SVG small.
  const runs: { x: number; y: number; w: number; c: string }[] = [];
  rows.forEach((row, y) => {
    let x = 0;
    while (x < row.length) {
      const ch = row[x];
      let w = 1;
      while (x + w < row.length && row[x + w] === ch) w++;
      if (fill[ch]) runs.push({ x, y, w, c: fill[ch] });
      x += w;
    }
  });
</script>

<svg class="moa-mark" width={size} height={size} viewBox="0 -0.5 16 16" shape-rendering="crispEdges" aria-hidden="true">
  {#each runs as r (r.x + "," + r.y)}<rect x={r.x} y={r.y} width={r.w} height="1" fill={r.c} />{/each}
</svg>

<style>
  .moa-mark { flex: none; display: block; image-rendering: pixelated; }
</style>
