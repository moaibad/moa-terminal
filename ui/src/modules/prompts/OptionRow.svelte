<script lang="ts">
  // One row of a card's options. Shared so a question looks the same
  // whether its options came from the agent's API or were read off its
  // screen; what a click does is the card's business, not the row's.
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";

  let {
    label,
    hint = "",
    // The badge at the head of the row: its number, a tick box, the
    // write-in pencil, or nothing (a permission's plain buttons).
    mark = "none",
    index = 0,
    on = false, // ticked, chosen, or the answer going out
    current = false, // where the TUI's own cursor stands
    disabled = false,
    busy = false, // this row's answer is on its way
    // A permission's Yes/No sit side by side rather than as a list.
    compact = false,
    role,
    onclick,
  }: {
    label: string;
    hint?: string;
    mark?: "number" | "check" | "pencil" | "none";
    index?: number;
    on?: boolean;
    current?: boolean;
    disabled?: boolean;
    busy?: boolean;
    compact?: boolean;
    role?: "checkbox" | "radio";
    onclick?: () => void;
  } = $props();
</script>

<button class="opt" class:on class:current class:compact {role} aria-checked={role ? on : undefined} {disabled} {onclick}>
  {#if mark === "number"}<span class="num">{index + 1}</span>
  {:else if mark === "check"}<span class="num">{#if on}<Icon name="check" size={12} />{/if}</span>
  {:else if mark === "pencil"}<Icon name="pencil" size={13} />{/if}
  <span class="label">{label}</span>
  {#if busy}<span class="end"><Spinner size={12} /></span>
  {:else if hint}<span class="faint hint">{hint}</span>{/if}
</button>

<style>
  /* Scoped, these beat the global button:hover; so hover and press are
     spelled out here or a row gives no feedback at all. */
  .opt { display: flex; gap: 10px; align-items: center; width: 100%; text-align: left; background: transparent; border: 1px solid transparent; border-radius: var(--menu-item-radius); padding: 7px 8px; color: var(--text); transition: background 0.12s, border-color 0.12s, transform 0.06s; }
  .opt:hover:not(:disabled), .opt:focus-visible { background: var(--bg-3); outline: none; }
  .opt:active:not(:disabled) { background: var(--accent-bg); transform: scale(0.992); }
  .opt:focus-visible { border-color: var(--border-strong); }
  .opt:disabled { opacity: 0.5; cursor: default; }
  .opt.compact { width: auto; border-color: var(--border-strong); padding: 5px 12px; }
  /* The row whose answer is going out stays lit while it is disabled. */
  .opt.on, .opt.on:disabled { opacity: 1; background: var(--accent-bg); border-color: var(--border-strong); }
  .opt.current { border-color: var(--border-strong); background: var(--bg-2); }
  .num { flex: none; display: inline-grid; place-items: center; width: 20px; height: 20px; border: 1px solid var(--border-strong); border-radius: 6px; font-size: 11px; color: var(--text-3); font-variant-numeric: tabular-nums; transition: color 0.12s, border-color 0.12s, background 0.12s; }
  .opt:hover:not(:disabled) .num { color: var(--text); border-color: var(--text-3); }
  .opt.on .num { background: var(--primary-bg); border-color: var(--primary-border); color: var(--primary-fg); }
  .label { font-weight: 500; }
  .hint, .end { margin-left: auto; font-size: 12px; text-align: right; }
  .end { display: inline-flex; }
</style>
