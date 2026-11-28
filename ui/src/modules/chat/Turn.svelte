<script lang="ts">
  import type { Message } from "../../core/types";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import { profileById } from "../profiles/store.svelte";
  import { tabs } from "../tabs/store.svelte";
  import { formatElapsed } from "./activity";
  import BlockView from "./BlockView.svelte";
  import CopyButton from "./CopyButton.svelte";
  import ToolGroup from "./ToolGroup.svelte";
  import { formatStats, lastEditKey, segments, turnStats, turnText } from "./turns";
  import { when } from "./when";

  // One agent turn: its consecutive assistant messages, shown as one reply.
  let { messages, sessionId = "", openLastEdit = false }: { messages: Message[]; sessionId?: string; openLastEdit?: boolean } = $props();
  const segs = $derived(segments(messages));
  const openKey = $derived(openLastEdit ? lastEditKey(segs) : "");
  const stats = $derived(formatStats(turnStats(messages), formatElapsed));
  const hasText = $derived(messages.some((m) => m.blocks?.some((b) => b.kind === "text" && b.text?.trim())));
  const time = $derived(when(messages[0]?.time));
  // Who answered: the tab's agent. The model is left out on purpose: the tab
  // only knows its current model, which may not be the one that wrote an
  // older reply.
  const session = $derived(tabs.sessions.find((s) => s.id === sessionId));
  const agent = $derived(session ? (profileById(session.profileId)?.name ?? session.provider) : "");
</script>

<div class="assistant">
  {#if session}
    <div class="who">
      <ProviderLogo provider={session.provider} size={15} />
      <span class="agent">{agent}</span>
      {#if time}<span class="faint">· {time}</span>{/if}
    </div>
  {/if}
  {#each segs as s (s.key)}
    {#if s.kind === "tools"}
      <ToolGroup seg={s} {sessionId} {openKey} />
    {:else}
      <BlockView block={s.block} {sessionId} open={s.key === openKey} />
    {/if}
  {/each}
  {#if stats || hasText || (time && !session)}
    <div class="foot faint">
      {#if stats}<span>{stats}</span>{/if}
      {#if time && !session}<span class="hover">{time}</span>{/if}
      {#if hasText}<span class="hover"><CopyButton text={() => turnText(messages)} label="Copy reply" /></span>{/if}
    </div>
  {/if}
</div>

<style>
  .assistant { display: flex; flex-direction: column; max-width: 100%; }
  .who { display: flex; align-items: center; gap: 7px; font-size: 12px; margin-bottom: 4px; color: var(--text); }
  .agent { font-weight: 600; }
  .foot { display: flex; align-items: center; gap: 8px; font-size: 11px; min-height: 20px; opacity: 0.75; }
  .hover { opacity: 0; transition: opacity 0.12s; }
  .assistant:hover .hover, .hover:focus-within { opacity: 1; }
</style>
