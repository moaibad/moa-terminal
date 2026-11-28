<script lang="ts">
  // Usage left for every profile that reports it, one section each.
  import Icon from "../../core/ui/Icon.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import { config } from "../profiles/store.svelte";
  import { grouped, left, untilReset } from "./format";
  import { refreshUsage, usage } from "./store.svelte";

  const profiles = $derived((config.snap?.profiles ?? []).filter((p) => p.capabilities.usage));
</script>

<div class="panel">
  <div class="title">Usage left</div>
  {#each profiles as p (p.id)}
    {@const data = usage.byProfile[p.id]}
    <section>
      <div class="head">
        <span class="name"><ProviderLogo provider={p.provider} size={13} />{p.name}</span>
        <button class="ghost icon" title="Refresh {p.name} usage" onclick={() => refreshUsage(p.id)}>
          <Icon name="refresh" size={13} spin={usage.refreshing} />
        </button>
      </div>
      {#if !data || !data.windows?.length}
        <div class="faint small">{data?.error ? data.error : p.provider === "claude" ? "Shows up after the first reply." : "No data yet."}</div>
      {:else}
        {@const groups = grouped(data.windows)}
        {#each groups as [group, ws] (group)}
          {#if groups.length > 1}<div class="group">{group}</div>{/if}
          {#each ws as w (w.name)}
            <div class="row">
              <span>{w.name}</span>
              <span class="muted">{w.disabled ? "off" : `${left(w)}%`}{#if untilReset(w.resetsAt)} · resets in {untilReset(w.resetsAt)}{/if}</span>
            </div>
            {#if !w.disabled}
              <div class="bar"><div class="fill" class:low={left(w) < 20} style="width:{left(w)}%"></div></div>
            {/if}
          {/each}
        {/each}
      {/if}
    </section>
  {:else}
    <div class="faint small">No profile reports usage.</div>
  {/each}
</div>

<style>
  .panel { display: flex; flex-direction: column; gap: 10px; }
  .title { font-weight: 600; }
  section { display: flex; flex-direction: column; gap: 3px; }
  section + section { border-top: 1px solid var(--border); padding-top: 8px; }
  .head { display: flex; justify-content: space-between; align-items: center; }
  .name { display: inline-flex; align-items: center; gap: 7px; font-weight: 600; font-size: 12.5px; }
  .icon { padding: 2px 4px; }
  .group { font-size: 11px; color: var(--text-3); margin-top: 4px; }
  .row { display: flex; justify-content: space-between; gap: 12px; font-size: 12px; }
  .bar { height: 4px; background: var(--bg-3); border-radius: 2px; margin-bottom: 3px; }
  .fill { height: 4px; background: var(--usage-bar); border-radius: 2px; }
  .fill.low { background: var(--danger); }
  .small { font-size: 12px; }
</style>
