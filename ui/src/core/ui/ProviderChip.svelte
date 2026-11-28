<script lang="ts">
  // A profile: its provider's logo and its name (menus, the history dialog).
  import ProviderLogo from "./ProviderLogo.svelte";

  let { provider, name, dim = false }: { provider: string; name: string; dim?: boolean } = $props();
</script>

<span class="chip" class:dim><ProviderLogo {provider} size={13} />{name}</span>

<style>
  .chip { flex: none; display: inline-flex; align-items: center; gap: 6px; font-size: 12px; line-height: 1; color: var(--text-2); white-space: nowrap; }
  .chip :global(.logo) { color: var(--text); }
  .dim, .dim :global(.logo) { color: var(--text-3); }
</style>
