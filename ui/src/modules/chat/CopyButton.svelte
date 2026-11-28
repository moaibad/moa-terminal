<script lang="ts">
  import Icon from "../../core/ui/Icon.svelte";

  let { text, label = "Copy" }: { text: () => string; label?: string } = $props();
  let copied = $state(false);

  function copy() {
    void navigator.clipboard.writeText(text());
    copied = true;
    setTimeout(() => (copied = false), 1200);
  }
</script>

<button class="copy ghost" onclick={copy} title={label}><Icon name={copied ? "check" : "copy"} size={12} />{copied ? "Copied" : label}</button>

<style>
  .copy { display: inline-flex; align-items: center; gap: 4px; font-size: 11px; padding: 1px 6px; color: var(--text-3); }
  .copy:hover { color: var(--text); }
</style>
