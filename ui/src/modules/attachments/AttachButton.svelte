<script lang="ts">
  // The attach button in the chat bar. ChatBar also hands it paste and drop
  // events; they return true when they took the event (an image or file).
  import type { Session } from "../../core/types";

  let { session, text = $bindable() }: { session: Session; text: string } = $props();

  export function paste(e: ClipboardEvent): boolean {
    void e;
    void text;
    return false;
  }

  export function drop(e: DragEvent): boolean {
    void e;
    return false;
  }
</script>

<!-- Placeholder until the feature lands. -->
{#if false}{session.id}{/if}
