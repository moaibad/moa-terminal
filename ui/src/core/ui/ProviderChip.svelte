<script lang="ts">
  // A profile's name in its provider's color (tabs, history, menus).
  let { provider, name, dim = false }: { provider: string; name: string; dim?: boolean } = $props();
</script>

<span class="chip" class:dim style="--c: var(--p-{provider}, var(--text-2))">{name}</span>

<style>
  .chip { flex: none; font-size: 10.5px; line-height: 1; padding: 3px 5px; border-radius: 4px; background: var(--bg-2); color: var(--c); white-space: nowrap; }
  .dim { color: var(--text-3); }
</style>
