<script lang="ts">
  // The box for an answer the user types instead of picking. Both cards
  // show one, so it reads as part of the question rather than as one more
  // option — which is how the agent's own "type your own" row was read.
  import Icon from "../../core/ui/Icon.svelte";
  import Spinner from "../../core/ui/Spinner.svelte";

  let {
    value = $bindable(""),
    placeholder = "Or type your own answer, then Enter",
    disabled = false,
    busy = false,
    focus = false,
    send = false,
    onsend,
    onleave,
  }: {
    value?: string;
    placeholder?: string;
    disabled?: boolean;
    busy?: boolean;
    focus?: boolean;
    /** Enter, or the Send button where there is one. */
    onsend?: () => void;
    /** The field lost the focus with something in it: a card that keeps
     *  answers (FormCard) records it without moving on. */
    onleave?: () => void;
    /** Whether the box carries its own Send button: a card that sends the
     *  answer straight away has one, a form sends with Next or Submit. */
    send?: boolean;
  } = $props();
</script>

<div class="writein">
  <Icon name="pencil" size={13} />
  <input
    class="said"
    {placeholder}
    {disabled}
    bind:value
    {@attach (el) => {
      if (focus) el.focus();
    }}
    onblur={() => onleave?.()}
    onkeydown={(e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        onsend?.();
      }
    }}
  />
  {#if send}
    <button class="primary" disabled={disabled || !value.trim()} onclick={() => onsend?.()}>
      {#if busy}<Spinner size={12} />{/if} Send
    </button>
  {/if}
</div>

<style>
  .writein { display: flex; gap: 8px; align-items: center; padding: 2px 6px 0; color: var(--text-3); }
  .said { flex: 1; min-width: 0; padding: 6px 9px; font-size: 13px; color: var(--text); background: var(--term-bg); border: 1px solid var(--border-strong); border-radius: var(--menu-item-radius); }
  .said:focus { outline: none; border-color: var(--accent); }
  .primary { display: inline-flex; align-items: center; gap: 6px; padding: 4px 12px; }
</style>
