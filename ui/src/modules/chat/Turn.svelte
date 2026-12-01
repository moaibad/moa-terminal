<script lang="ts">
  import type { Message } from "../../core/types";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import { profileById, projectById } from "../profiles/store.svelte";
  import { tabs } from "../tabs/store.svelte";
  import { formatElapsed } from "./activity";
  import BlockView from "./BlockView.svelte";
  import CopyButton from "./CopyButton.svelte";
  import Line from "./Line.svelte";
  import { rowOpen, toggleRow } from "./store.svelte";
  import ToolGroup from "./ToolGroup.svelte";
  import { workLine } from "./toolline";
  import { formatStats, segments, turnRows, turnStats, turnText } from "./turns";
  import { when } from "./when";

  // One agent turn: its consecutive assistant messages, shown as one reply.
  // What it did on the way folds behind one line once it is done, so the
  // answer is what the eye lands on.
  let { messages, sessionId = "" }: { messages: Message[]; sessionId?: string } = $props();
  const segs = $derived(segments(messages));
  const rows = $derived(turnRows(segs));
  const stats = $derived(turnStats(messages));
  const statsLine = $derived(formatStats(stats, formatElapsed));
  const hasText = $derived(messages.some((m) => m.blocks?.some((b) => b.kind === "text" && b.text?.trim())));
  const time = $derived(when(messages[0]?.time));
  // A turn still under way shows its steps; only a finished one folds them.
  const running = $derived(messages.some((m) => m.blocks?.some((b) => b.kind === "tool" && b.tool?.status === "running")));
  // Who answered: the tab's agent. The model is left out on purpose: the tab
  // only knows its current model, which may not be the one that wrote an
  // older reply.
  const session = $derived(tabs.sessions.find((s) => s.id === sessionId));
  const agent = $derived(session ? (profileById(session.profileId)?.name ?? session.provider) : "");
  // Paths inside the session's folder show relative to it.
  const dir = $derived(session ? (projectById(session.projectId)?.dir ?? "") : "");
  // The turn's own duration belongs to its work; with the work in several
  // runs, no single one of them owns it.
  const workRuns = $derived(rows.filter((r) => r.kind === "work").length);
</script>

<div class="assistant">
  {#if session}
    <div class="who">
      <ProviderLogo provider={session.provider} size={15} />
      <span class="agent">{agent}</span>
      {#if time}<span class="faint">· {time}</span>{/if}
    </div>
  {/if}
  {#each rows as row (row.key)}
    {#if row.kind === "work"}
      {@const fold = workLine(row.tools, workRuns === 1 ? stats.durationMs : undefined, formatElapsed)}
      {@const open = rowOpen(sessionId, row.key, running)}
      {#if !running}
        <Line
          icon={fold.failed ? "alert" : "check"}
          label={fold.label}
          note={fold.note}
          iconTone={fold.failed ? "danger" : ""}
          noteTone={fold.failed ? "danger" : ""}
          name={open ? "Hide the work" : "Show the work"}
          opens
          chevron
          {open}
          onclick={() => toggleRow(sessionId, row.key, open)}
        />
      {/if}
      {#if running || open}
        <div class="work" class:inset={!running}>
          {#each row.segs as s (s.key)}
            {#if s.kind === "tools"}
              <ToolGroup seg={s} {sessionId} {dir} />
            {:else}
              <BlockView block={s.block} {sessionId} {dir} thoughtKey={s.key} />
            {/if}
          {/each}
        </div>
      {/if}
    {:else if row.kind === "tools"}
      <ToolGroup seg={row} {sessionId} {dir} />
    {:else}
      <BlockView block={row.block} {sessionId} {dir} thoughtKey={row.key} />
    {/if}
  {/each}
  {#if statsLine || hasText || (time && !session)}
    <div class="foot faint">
      {#if statsLine}<span>{statsLine}</span>{/if}
      {#if time && !session}<span class="hover">{time}</span>{/if}
      {#if hasText}<span class="hover"><CopyButton text={() => turnText(messages)} label="Copy reply" /></span>{/if}
    </div>
  {/if}
</div>

<style>
  .assistant { display: flex; flex-direction: column; max-width: 100%; }
  .who { display: flex; align-items: center; gap: 7px; font-size: 12px; margin-bottom: 4px; color: var(--text); }
  .agent { font-weight: 600; }
  /* The work a fold opens to starts under the line's words; a turn still
     under way has no fold line to sit under. */
  .work { display: flex; flex-direction: column; min-width: 0; }
  .work.inset { padding-left: 21px; }
  .foot { display: flex; align-items: center; gap: 8px; font-size: 11px; min-height: 20px; opacity: 0.75; }
  .hover { opacity: 0; transition: opacity 0.12s; }
  .assistant:hover .hover, .hover:focus-within { opacity: 1; }
</style>
