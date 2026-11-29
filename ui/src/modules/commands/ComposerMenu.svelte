<script lang="ts">
  // The "/" (slash commands) and "@" (project files) menu over the chat bar.
  // ChatBar hands it every keydown first; keydown() returns true when the
  // menu used the key (arrows, Enter, Tab, Esc while open).
  import { tick, untrack } from "svelte";
  import type { CommandOption, FileEntry, Session } from "../../core/types";
  import { profileById } from "../profiles/store.svelte";
  import { listCommands, listFiles } from "./api";
  import { applyInsert, formatCommand, formatFile, rankCommands, tokenAt, tokenKey, type Token } from "./composer";

  let { session, text = $bindable(), box }: { session: Session; text: string; box: HTMLTextAreaElement | undefined } = $props();

  interface Item { key: string; label: string; detail?: string; tag?: string; insert: string }

  const debounce = 120;

  let caret = $state(0);
  let focused = $state(false);
  let disabled = $state(false);
  let dismissed = $state("");
  let selected = $state(0);
  let commands = $state<CommandOption[] | null>(null);
  let files = $state<FileEntry[]>([]);
  let list = $state<HTMLElement>();
  let fileSeq = 0;

  const canCommands = $derived(!!profileById(session.profileId)?.capabilities.commands);
  const token = $derived<Token | null>(focused && !disabled ? tokenAt(text, caret) : null);
  const active = $derived(token && tokenKey(token) !== dismissed && (token.kind === "@" || canCommands) ? token : null);
  const items = $derived.by<Item[]>(() => {
    if (!active) return [];
    if (active.kind === "/")
      return rankCommands(commands ?? [], active.query).map((c) => ({
        key: c.name, label: formatCommand(c.name), detail: c.description, tag: c.source, insert: formatCommand(c.name),
      }));
    return files.map((f) => ({ key: f.path, label: f.dir ? f.path + "/" : f.path, insert: formatFile(f.path, f.dir) }));
  });
  const open = $derived(items.length > 0);

  // Caret and focus live in the DOM; mirror them so the token is derived.
  function sync() {
    if (!box) return;
    caret = box.selectionStart ?? text.length;
    focused = document.activeElement === box;
    disabled = box.disabled;
  }

  $effect(() => {
    const el = box;
    if (!el) return;
    const blur = () => (focused = false);
    for (const ev of ["input", "click", "keyup", "focus", "select"]) el.addEventListener(ev, sync);
    el.addEventListener("blur", blur);
    // Disabling the box (session ended, a menu opened in the terminal) must
    // close the menu even when no event fires.
    const mo = new MutationObserver(sync);
    mo.observe(el, { attributes: true, attributeFilter: ["disabled"] });
    sync();
    return () => {
      for (const ev of ["input", "click", "keyup", "focus", "select"]) el.removeEventListener(ev, sync);
      el.removeEventListener("blur", blur);
      mo.disconnect();
    };
  });

  // Text set from outside (send, draft recall) moves the caret too.
  $effect(() => {
    void text;
    queueMicrotask(sync);
  });

  // A new token clears an Esc and starts at the top.
  let lastKey = "";
  $effect(() => {
    const k = token ? tokenKey(token) + token.query : "";
    if (k === lastKey) return;
    lastKey = k;
    selected = 0;
    if (!token || (dismissed && tokenKey(token) !== dismissed)) dismissed = "";
  });

  // Only what the requests depend on, so moving the caret inside a token
  // doesn't ask again.
  const commandsWanted = $derived(active?.kind === "/");
  const fileQuery = $derived(active?.kind === "@" ? active.query : null);

  // Asked once when the tab's composer appears, so the agent's own list
  // (claude's takes a few seconds to read) is ready by the first "/".
  $effect(() => {
    const id = session.id;
    untrack(() => {
      if (commands === null) listCommands(id).then((l) => (commands ??= l), () => {});
    });
  });

  // Asked again each time a "/" menu opens (the client keeps the reply for
  // a while), so commands added meanwhile show up; the last list stays
  // shown until the new one arrives.
  $effect(() => {
    if (!commandsWanted) return;
    const id = session.id;
    const t = setTimeout(() => {
      listCommands(id).then(
        (l) => (commands = l),
        () => {},
      );
    }, untrack(() => commands === null) ? 0 : debounce);
    return () => clearTimeout(t);
  });

  $effect(() => {
    const q = fileQuery;
    if (q === null) return;
    const id = session.id;
    const seq = ++fileSeq;
    const t = setTimeout(() => {
      listFiles(id, q).then(
        (l) => seq === fileSeq && (files = l),
        () => seq === fileSeq && (files = []),
      );
    }, debounce);
    return () => clearTimeout(t);
  });

  $effect(() => {
    void selected;
    list?.querySelector(".on")?.scrollIntoView({ block: "nearest" });
  });

  async function choose(i: number) {
    const t = active;
    const it = items[i];
    if (!t || !it) return;
    const r = applyInsert(text, t, it.insert);
    text = r.text;
    await tick();
    box?.focus();
    box?.setSelectionRange(r.caret, r.caret);
    sync();
  }

  export function keydown(e: KeyboardEvent): boolean {
    if (!open || !active || e.isComposing || e.ctrlKey || e.altKey || e.metaKey) return false;
    const n = items.length;
    switch (e.key) {
      case "ArrowDown":
        selected = (selected + 1) % n;
        break;
      case "ArrowUp":
        selected = (selected - 1 + n) % n;
        break;
      case "Enter":
      case "Tab":
        if (e.shiftKey) return false;
        void choose(selected);
        break;
      case "Escape":
        dismissed = tokenKey(active);
        break;
      default:
        return false;
    }
    e.preventDefault();
    return true;
  }
</script>

{#if open}
  <div class="menu" role="listbox" aria-label={active?.kind === "/" ? "Commands" : "Files"} bind:this={list}>
    {#each items as it, i (it.key)}
      <button
        class="item"
        class:on={i === selected}
        role="option"
        aria-selected={i === selected}
        tabindex="-1"
        onmousedown={(e) => e.preventDefault()}
        onmousemove={() => (selected = i)}
        onclick={() => void choose(i)}
      >
        <span class="label mono">{it.label}</span>
        {#if it.detail}<span class="detail">{it.detail}</span>{/if}
        {#if it.tag}<span class="tag">{it.tag}</span>{/if}
      </button>
    {/each}
  </div>
{/if}

<style>
  .menu {
    position: absolute; left: 0; right: 0; bottom: calc(100% + 6px); z-index: 20;
    max-height: 280px; overflow-y: auto; padding: var(--menu-pad);
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); box-shadow: var(--pop-shadow);
  }
  .item { display: flex; align-items: baseline; gap: 10px; width: 100%; padding: 5px 8px; border: 0; border-radius: var(--menu-item-radius); background: transparent; color: var(--text-2); text-align: left; font-size: 12.5px; }
  .item.on { background: var(--accent-bg); color: var(--text); }
  .label { flex: none; color: var(--text); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 100%; }
  .detail { flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .tag { flex: none; margin-left: auto; font-size: 11px; color: var(--text-3); }
</style>
