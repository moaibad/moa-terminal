<script lang="ts">
  // The effort chip in the chat bar (filled in by the per-model efforts work).
  import type { Session } from "../../core/types";

  let { session }: { session: Session } = $props();
</script>

<!-- Placeholder until the feature lands. -->
{#if false}{session.id}{/if}
