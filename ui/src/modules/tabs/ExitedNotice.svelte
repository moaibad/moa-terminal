<script lang="ts">
  import type { Session } from "../../core/types";
  import { closeSession, rerun } from "./store.svelte";

  let { session }: { session: Session } = $props();
</script>

<div class="notice">
  The agent exited (code {session.exitCode}).
  <button class="ghost link" onclick={() => void rerun(session)}>Run again</button>
  ·
  <button class="ghost link" onclick={() => void closeSession(session.id)}>Close</button>
</div>

<style>
  .notice { margin: 8px 14px 0; padding: 8px 10px; border: 1px solid var(--border); border-radius: var(--radius); background: var(--bg-1); color: var(--text-2); }
  .link { color: var(--accent); padding: 0 4px; text-decoration: underline; }
</style>
