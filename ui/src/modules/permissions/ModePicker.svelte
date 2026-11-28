<script lang="ts">
  // The permission mode chip in the chat bar ("Ask first", "Accept edits"…).
  import type { Session } from "../../core/types";

  let { session }: { session: Session } = $props();
</script>

<!-- Placeholder until the feature lands. -->
{#if false}{session.id}{/if}
