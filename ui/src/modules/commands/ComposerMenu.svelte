<script lang="ts">
  // The "/" (slash commands) and "@" (project files) menu over the chat bar.
  // ChatBar hands it every keydown first; keydown() returns true when the
  // menu used the key (arrows, Enter, Tab, Esc while open).
  import type { Session } from "../../core/types";

  let { session, text = $bindable(), box }: { session: Session; text: string; box: HTMLTextAreaElement | undefined } = $props();

  export function keydown(e: KeyboardEvent): boolean {
    void e;
    void text;
    return false;
  }
</script>

<!-- Placeholder until the feature lands. -->
{#if false}{session.id}{box?.id}{/if}
