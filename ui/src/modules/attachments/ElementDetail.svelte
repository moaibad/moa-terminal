<script lang="ts">
  // What goes with the message for an element picked in the Browser, shown
  // above its chip as Claude Code does: its picture, tag and text, and on
  // request the rest the agent gets (attributes, selector, styles, HTML,
  // siblings).
  import Icon from "../../core/ui/Icon.svelte";
  import type { PickedElement } from "./store.svelte";

  let { element, picture }: { element: PickedElement; picture?: string } = $props();

  let more = $state(false);
  let fullHtml = $state(false);
  let fullSiblings = $state(false);

  const attrs = $derived(Object.entries(element.attributes));
  const extra = $derived(
    [attrs.length > 0, !!element.selector, element.styles.length > 0, !!element.html, !!element.siblings].filter(Boolean).length,
  );
  // Long code shows its start until asked for the rest.
  const LONG = 240;
  const cut = (s: string, all: boolean) => (all || s.length <= LONG ? s : s.slice(0, LONG) + "…");
</script>

<div class="detail moa-pop" role="dialog" aria-label="Picked element">
  <div class="head"><Icon name="pointer" size={13} /> Included with your message</div>
  {#if picture}<img class="pic" src={picture} alt="" />{/if}
  <div class="grid">
    <span class="k">Element</span><code class="v">{element.label}</code>
    {#if element.text}<span class="k">Text</span><span class="v text">{element.text}</span>{/if}
  </div>
  {#if extra}
    <button class="ghost toggle" onclick={() => (more = !more)}>
      <Icon name={more ? "chevron-down" : "chevron-right"} size={12} />
      {more ? "Hide details" : `Show ${extra} more details`}
    </button>
  {/if}
  {#if more}
    {#if attrs.length}
      <div class="sec">Attributes</div>
      <div class="kv">
        {#each attrs as [k, v] (k)}<span class="k mono">{k}</span><span class="v mono">{v}</span>{/each}
      </div>
    {/if}
    {#if element.selector}
      <div class="sec">Selector</div>
      <pre>{element.selector}</pre>
    {/if}
    {#if element.styles.length}
      <div class="sec">Computed styles</div>
      <div class="kv">
        {#each element.styles as [k, v] (k)}<span class="k mono">{k}</span><span class="v mono">{v}</span>{/each}
      </div>
    {/if}
    {#if element.html}
      <div class="sec">HTML {#if element.html.length > LONG}<button class="ghost link" onclick={() => (fullHtml = !fullHtml)}>{fullHtml ? "Show less" : "Show more"}</button>{/if}</div>
      <pre>{cut(element.html, fullHtml)}</pre>
    {/if}
    {#if element.siblings}
      <div class="sec">Siblings {#if element.siblings.length > LONG}<button class="ghost link" onclick={() => (fullSiblings = !fullSiblings)}>{fullSiblings ? "Show less" : "Show more"}</button>{/if}</div>
      <pre>{cut(element.siblings, fullSiblings)}</pre>
    {/if}
  {/if}
</div>

<style>
  .detail {
    position: absolute; left: 0; bottom: calc(100% + 6px); z-index: 45; width: 360px; max-width: calc(100vw - 40px); max-height: 440px; overflow: auto;
    display: flex; flex-direction: column; gap: 8px; padding: 12px;
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); box-shadow: var(--pop-shadow);
    font-size: 12px; color: var(--text);
  }
  .head { display: flex; align-items: center; gap: 6px; color: var(--text-2); }
  .pic { align-self: flex-start; max-width: 160px; max-height: 120px; border-radius: 6px; border: 1px solid var(--border); object-fit: contain; background: var(--bg-2); }
  .grid, .kv { display: grid; grid-template-columns: max-content 1fr; gap: 4px 12px; align-items: baseline; }
  .k { color: var(--text-2); }
  .v { min-width: 0; overflow-wrap: anywhere; }
  code.v, .mono { font-family: var(--mono, monospace); font-size: 11.5px; }
  .text { white-space: pre-wrap; display: -webkit-box; -webkit-line-clamp: 4; line-clamp: 4; -webkit-box-orient: vertical; overflow: hidden; }
  .toggle { display: flex; align-items: center; gap: 5px; align-self: flex-start; padding: 2px 0; color: var(--text-2); font-size: 12px; }
  .toggle:hover { color: var(--text); }
  .sec { display: flex; justify-content: space-between; align-items: center; margin-top: 4px; color: var(--text-2); font-weight: 600; }
  .link { font-weight: 400; font-size: 11.5px; padding: 0 2px; color: var(--text-2); }
  .link:hover { color: var(--text); }
  pre { margin: 0; padding: 8px; border-radius: 6px; background: var(--bg-2); font-family: var(--mono, monospace); font-size: 11.5px; white-space: pre-wrap; overflow-wrap: anywhere; }
</style>
