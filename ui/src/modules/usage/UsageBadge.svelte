<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";
  import type { UsageWindow } from "../../core/types";
  import { selectedProfile } from "../profiles/store.svelte";
  import { refreshUsage, usage } from "./store.svelte";

  const profile = $derived(selectedProfile());
  const data = $derived(profile ? usage.byProfile[profile.id] : undefined);
  const groups = $derived.by(() => {
    const out = new Map<string, UsageWindow[]>();
    for (const w of data?.windows ?? []) {
      if (!out.has(w.group)) out.set(w.group, []);
      out.get(w.group)!.push(w);
    }
    return [...out.entries()];
  });

  function untilReset(iso?: string): string {
    if (!iso) return "";
    const ms = Date.parse(iso) - Date.now();
    if (!(ms > 0)) return "";
    const h = Math.floor(ms / 3600000);
    const m = Math.floor((ms % 3600000) / 60000);
    return h >= 24 ? `${Math.floor(h / 24)}h ${h % 24}j` : h > 0 ? `${h}j ${m}m` : `${m}m`;
  }

  // Bars always show what is left, so every provider reads the same way.
  function left(w: UsageWindow): number {
    const v = w.kind === "used" ? 100 - w.pct : w.pct;
    return Math.max(0, Math.min(100, Math.round(v)));
  }
</script>

{#if profile?.capabilities.usage}
  <div class="usage">
    <div class="head">
      <span class="faint">Sisa usage</span>
      <button class="ghost icon" title="Muat ulang usage" onclick={() => refreshUsage(profile.id)}>
        <Icon name="refresh" size={13} spin={usage.refreshing} />
      </button>
    </div>
    {#if !data || data.windows.length === 0}
      <div class="faint small">{data?.error ? data.error : profile.provider === "claude" ? "Muncul setelah balasan pertama." : "Belum ada data."}</div>
    {:else}
      {#each groups as [group, ws] (group)}
        {#if groups.length > 1}<div class="group">{group}</div>{/if}
        {#each ws as w (w.name)}
          <div class="row">
            <span>{w.name}</span>
            <span class="muted">{w.disabled ? "nonaktif" : `${left(w)}%`}{#if untilReset(w.resetsAt)} · {untilReset(w.resetsAt)}{/if}</span>
          </div>
          {#if !w.disabled}
            <div class="bar"><div class="fill" class:low={left(w) < 20} style="width:{left(w)}%"></div></div>
          {/if}
        {/each}
      {/each}
    {/if}
  </div>
{/if}

<style>
  .usage { border: 1px solid var(--border); border-radius: var(--radius); padding: 8px; display: flex; flex-direction: column; gap: 3px; }
  .head { display: flex; justify-content: space-between; align-items: center; }
  .icon { padding: 2px 4px; }
  .group { font-size: 11px; color: var(--text-3); margin-top: 4px; }
  .row { display: flex; justify-content: space-between; font-size: 12px; }
  .bar { height: 4px; background: var(--bg-3); border-radius: 2px; margin-bottom: 3px; }
  .fill { height: 4px; background: var(--accent); border-radius: 2px; }
  .fill.low { background: var(--danger); }
  .small { font-size: 12px; }
</style>
