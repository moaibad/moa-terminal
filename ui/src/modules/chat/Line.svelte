<script lang="ts">
  import type { Snippet } from "svelte";
  import Icon from "../../core/ui/Icon.svelte";

  // One quiet line of what the agent did: an icon, what it was, a path or a
  // command in the code font, and its figures at the right. A call's own row
  // shows its chevron only under the pointer, so a run of them stays still;
  // a line standing in for rows that are out of sight asks for `chevron`,
  // since nothing else says there is more behind it.
  let {
    icon = "",
    spin = false,
    label = "",
    detail = "",
    dim = "",
    note = "",
    tone = "",
    iconTone = "",
    noteTone = "",
    opens = false,
    open = false,
    chevron = false,
    name = "",
    onclick,
    right,
  }: {
    icon?: string;
    spin?: boolean;
    label?: string;
    /** A path or a command, in the code font. */
    detail?: string;
    /** The folder of a path outside the session's, faint after it. */
    dim?: string;
    note?: string;
    tone?: "" | "danger" | "now";
    /** Colours the icon alone, for a line whose words should stay quiet. */
    iconTone?: "" | "danger";
    noteTone?: "" | "danger";
    opens?: boolean;
    open?: boolean;
    /** Keeps the chevron in sight at rest, for a line worth opening. */
    chevron?: boolean;
    /** What the line is called for a click, when its words don't say. */
    name?: string;
    onclick?: () => void;
    right?: Snippet;
  } = $props();
</script>

{#snippet body()}
  <span class="glyph" class:danger={iconTone === "danger"}>
    {#if icon}<Icon name={icon} size={14} {spin} />{/if}
  </span>
  {#if label}<span class="label">{label}</span>{/if}
  {#if detail}<span class="detail mono">{detail}</span>{/if}
  {#if dim}<span class="dim mono">{dim}</span>{/if}
  {#if note}<span class="note" class:danger={noteTone === "danger"}>{note}</span>{/if}
  {#if opens}<span class="chev" class:shown={chevron}><Icon name={open ? "chevron-down" : "chevron-right"} size={11} /></span>{/if}
  <span class="gap"></span>
  {#if right}<span class="right">{@render right()}</span>{/if}
{/snippet}

{#if opens}
  <button class="line ghost" class:danger={tone === "danger"} class:now={tone === "now"} class:open aria-label={name || label} aria-expanded={open} {onclick}>
    {@render body()}
  </button>
{:else}
  <div class="line" class:danger={tone === "danger"} class:now={tone === "now"}>
    {@render body()}
  </div>
{/if}

<style>
  .line {
    display: flex;
    align-items: center;
    gap: 7px;
    width: 100%;
    min-width: 0;
    height: 24px;
    flex: none;
    border: 0;
    padding: 0;
    text-align: left;
    font-size: 12px;
    color: var(--text-2);
    background: none;
  }
  button.line { cursor: pointer; }
  button.line:hover { color: var(--text); }
  .danger { color: var(--danger); }
  .now { color: var(--accent); }
  .glyph { display: flex; align-items: center; justify-content: center; width: 14px; height: 14px; flex: none; }
  .label { flex: none; white-space: nowrap; }
  /* The path shrinks before anything else; shortPath has already cut it to
     the part worth reading. */
  .detail { flex: 0 1 auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .dim, .note { flex: none; color: var(--text-3); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-width: 0; }
  .dim { flex: 0 2 auto; }
  .note { flex: 0 3 auto; }
  .note.danger { color: var(--danger); }
  /* The family comes from the global .mono in theme.css. */
  .mono { font-size: 11.5px; }
  .chev { display: flex; flex: none; color: var(--text-3); opacity: 0; transition: opacity 0.12s; }
  button.line:hover .chev, button.line.open .chev, .chev.shown { opacity: 1; }
  .gap { flex: 1 1 auto; min-width: 0; }
  .right { display: flex; align-items: center; gap: 6px; flex: none; }
</style>
