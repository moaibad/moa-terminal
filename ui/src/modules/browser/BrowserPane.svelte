<script lang="ts">
  // The Browser pane next to a session's chat or terminal: a toolbar, and a
  // spot of the page left empty for the native web view, which the Go app
  // places over it (api.ts). Where moa's own menus or dialogs reach over
  // it, holes are cut in the view so they show through (overlays.ts); a
  // platform that can't do that takes the view off screen instead. It is
  // also off screen while the pane has nothing to show.
  import { untrack } from "svelte";
  import Icon from "../../core/ui/Icon.svelte";
  import Select from "../../core/ui/Select.svelte";
  import type { Session } from "../../core/types";
  import { openURL } from "../../core/wails";
  import * as api from "./api";
  import { watchOverlays } from "./overlays";
  import { browser, consoleToChat, openAddress, paneOf, refreshPorts, rememberedPort, rememberPort, screenshotToChat, toggleFull, togglePane, togglePick } from "./store.svelte";
  import { shown, SCREENS, ZOOMS, type Screen } from "./viewport";

  let { session }: { session: Session } = $props();

  const pct = (z: number) => `${Math.round(z * 100)}%`;
  const size = (s: { w: number; h: number }) => `${Math.round(s.w)} × ${Math.round(s.h)}`;

  // Each with the viewport it leaves a page at 100% browser zoom, as a
  // hint: the number the page is really given, not the monitor it came from.
  const SCREEN_OPTIONS: { value: Screen; label: string; hint?: string }[] = [
    { value: "fit", label: "Fit", hint: "the pane" },
    { value: "desktop", label: "Desktop", hint: size(SCREENS.desktop) },
    { value: "laptop", label: "Laptop", hint: size(SCREENS.laptop) },
    { value: "small", label: "Small laptop", hint: size(SCREENS.small) },
    { value: "tablet", label: "Tablet", hint: size(SCREENS.tablet) },
    { value: "phone", label: "Phone", hint: size(SCREENS.phone) },
  ];

  // The pane is keyed by the session, so its id never changes; the session
  // object does (every session.updated replaces it). Effects follow id, not
  // session: following the object hid and re-showed the page on each
  // update, which made it blink now and then.
  const id = $derived(session.id);
  // The pane renders only once togglePane made its state, so p is live state.
  const p = $derived(paneOf(id));
  let slot = $state<HTMLDivElement>();
  let covered = $state(false);
  let addr = $state("");
  let editing = $state(false);
  let showConsole = $state(false);
  let busy = $state("");

  const errors = $derived(p.console.filter((c) => c.level === "error").length);
  const remembered = $derived(rememberedPort(session.projectId));
  // A page that didn't load shows moa's own screen instead of Chromium's.
  const visible = $derived(api.nativePane && p.open && !!p.url && !covered && !p.loadError);
  const failedHost = $derived.by(() => {
    try {
      return p.loadError ? new URL(p.loadError.url).host || p.loadError.url : "";
    } catch {
      return p.loadError?.url ?? "";
    }
  });

  // The address bar follows the page unless the user is typing in it.
  $effect(() => {
    if (!editing) addr = p.url;
  });

  // The session's dev server ports, while the pane shows.
  $effect(() => {
    void id;
    const current = () => untrack(() => session);
    void refreshPorts(current());
    const t = setInterval(() => void refreshPorts(current()), 2000);
    return () => clearInterval(t);
  });

  $effect(() => {
    if (!slot) return;
    const el = slot;
    const sid = id;
    let stopped = false;
    let stop = () => {};
    // Holes are measured from the view, which an emulated screen narrows.
    const view = () => {
      const q = place();
      return q ? { left: q.rect.x, top: q.rect.y, right: q.rect.x + q.rect.width, bottom: q.rect.y + q.rect.height } : el.getBoundingClientRect();
    };
    void api.cutsHoles().then((cuts) => {
      if (stopped) return;
      stop = watchOverlays(view, (holes) => {
        if (cuts) void api.setHoles(sid, holes);
        else covered = holes.length > 0;
      });
    });
    return () => {
      stopped = true;
      stop();
      void api.setHoles(sid, []);
    };
  });

  // Where the native view goes, at what page zoom, and what the page will
  // believe its window is: the emulated screen shrunk until it fits the
  // slot, centered in whatever is left over. The view *is* the viewport,
  // so the screen has to fit whole — moa cannot hand a page 937 px of
  // height and show only 800 of them, and a view hanging out of the slot
  // would draw over moa's own UI.
  function place() {
    if (!slot) return null;
    const r = slot.getBoundingClientRect();
    const v = shown(p.screen, p.zoom, { w: r.width, h: r.height });
    return { ...v, rect: { x: r.left + (r.width - v.view.w) / 2, y: r.top + (r.height - v.view.h) / 2, width: v.view.w, height: v.view.h, zoom: v.scale } };
  }

  // Puts the view where it belongs, while one is on screen. Kept here so a
  // width or zoom change can move it without the effect below tearing the
  // view down and making it again.
  let replace: (() => void) | null = null;

  $effect(() => {
    const sid = id;
    if (!visible || !slot) {
      void api.hide(sid);
      return;
    }
    // Not a dependency: the page changing its address must not hide and
    // re-show the view (two calls that can reach the app in either order).
    // The url only matters for a view made by this call.
    const url = untrack(() => p.url);
    const update = () => {
      const q = place();
      if (!q || q.rect.width <= 0 || q.rect.height <= 0) return;
      p.scale = q.scale;
      p.fit = q.fit;
      p.viewport = q.viewport;
      api.show(sid, q.rect, url).catch((e) => (p.error = e instanceof Error ? e.message : String(e)));
    };
    replace = update;
    update();
    const ro = new ResizeObserver(update);
    ro.observe(slot);
    addEventListener("resize", update);
    return () => {
      replace = null;
      ro.disconnect();
      removeEventListener("resize", update);
      void api.hide(sid);
    };
  });

  // A screen or zoom pick moves the view that is already there: taking it
  // off screen and back laid the page out for the size it had in between.
  $effect(() => {
    void p.screen;
    void p.zoom;
    replace?.();
  });

  async function submit(e: Event) {
    e.preventDefault();
    editing = false;
    (document.activeElement as HTMLElement | null)?.blur();
    try {
      await openAddress(session, addr);
    } catch (err) {
      p.error = err instanceof Error ? err.message : String(err);
    }
  }

  async function choosePort(port: number) {
    if (!port) return;
    await openAddress(session, `http://localhost:${port}`).catch((e) => (p.error = String(e)));
  }

  // Web Inspector opens through SPI on macOS (there is no public call), so
  // it can stop working on some later macOS. If it does, the button says
  // so rather than looking broken, and names what still works.
  async function devTools() {
    if (await api.devTools(session.id)) return;
    p.error = "moa could not open Web Inspector here. Right click the page for Inspect Element, or open it in your browser.";
  }

  async function shot() {
    busy = "shot";
    try {
      await screenshotToChat(session.id);
    } catch (e) {
      p.error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = "";
    }
  }
</script>

<!-- Fullscreen covers the chat and terminal below the tab bar instead of
     replacing them: they keep their size beneath, so the agent's terminal is
     never resized by it. -->
<div class="pane" class:full={p.full} style={p.full ? "" : `width:${browser.panelWidth}px`}>
  <div class="bar">
    <button class="ghost ic" title="Back" onclick={() => api.go(session.id, "back")} disabled={!p.url}><Icon name="arrow-left" size={19} /></button>
    <button class="ghost ic" title="Forward" onclick={() => api.go(session.id, "forward")} disabled={!p.url}><Icon name="arrow-right" size={19} /></button>
    <button class="ghost ic" title="Reload" onclick={() => api.go(session.id, "reload")} disabled={!p.url}><Icon name="refresh" size={19} /></button>
    <form class="addr" onsubmit={submit}>
      <input bind:value={addr} onfocus={() => (editing = true)} onblur={() => (editing = false)} placeholder="Type a URL" aria-label="Address" spellcheck="false" />
    </form>
    <button class="ghost ic" title={p.full ? "Exit fullscreen" : "Fullscreen"} onclick={() => toggleFull(session.id)}><Icon name={p.full ? "minimize" : "maximize"} size={19} /></button>
    <button class="ghost ic" title="Close the Browser" onclick={() => togglePane(session)}><Icon name="x" size={19} /></button>
  </div>
  <div class="bar second">
    {#if p.ports.length}
      <Select title="Dev server port" value={p.port} placeholder="Port…" options={p.ports.map((x) => ({ value: x.port, label: `:${x.port}`, hint: x.process }))} onchange={(v) => void choosePort(v)} />
      {#if p.port}
        <label class="keep" title="Load this port first in this project's sessions">
          <input type="checkbox" checked={remembered === p.port} onchange={(e) => rememberPort(session.projectId, e.currentTarget.checked ? p.port : 0)} /> Always
        </label>
      {/if}
    {:else}
      <span class="faint small">No dev server</span>
    {/if}
    <span class="grow"></span>
    <Select title="The screen a visitor has" value={p.screen} align="right" options={SCREEN_OPTIONS} onchange={(v) => (p.screen = v)} />
    <Select
      title="The zoom a visitor set in their own browser: it divides their viewport, it does not magnify the picture"
      value={p.zoom}
      align="right"
      options={ZOOMS.map((z) => ({ value: z, label: pct(z) }))}
      onchange={(v) => (p.zoom = v)}
    />
    {#if p.viewport.w}
      <!-- The viewport the page is really laying out for, so no one has to
           work it out from the two pickers. -->
      <span class="vp" title={`The page lays out for ${size(p.viewport)} CSS pixels${p.fit < 1 ? `, drawn at ${pct(p.fit)} of life size to fit the pane` : ""}`}>
        {size(p.viewport)}{#if p.fit < 1}<span class="faint"> · {pct(p.fit)}</span>{/if}
      </span>
    {/if}
    <button class="ghost ic" class:on={p.picking} title="Pick an element for the agent" onclick={() => void togglePick(session.id)} disabled={!p.url}><Icon name="pointer" size={19} /></button>
    <button class="ghost ic" title="Screenshot into the chat bar" onclick={() => void shot()} disabled={!p.url || busy === "shot"}><Icon name={busy === "shot" ? "loader" : "camera"} size={19} spin={busy === "shot"} /></button>
    <span class="con">
      <button class="ghost ic" class:bad={errors > 0} title="Console errors" onclick={() => (showConsole = !showConsole)} disabled={!p.console.length}>
        <Icon name="alert" size={19} />{#if errors}<span class="n">{errors}</span>{/if}
      </button>
      {#if showConsole}
        <div class="console moa-pop" role="dialog" aria-label="Console">
          <div class="list">
            {#each p.console.slice().reverse() as c (c.at + c.text)}
              <div class="line" class:err={c.level === "error"}>{c.text}</div>
            {/each}
          </div>
          <div class="acts">
            <button onclick={() => (p.console = [])}>Clear</button>
            <button onclick={() => { consoleToChat(session.id); showConsole = false; }} disabled={!errors}>Errors to the chat bar</button>
          </div>
        </div>
      {/if}
    </span>
    <button class="ghost ic" title="Developer tools" onclick={() => void devTools()} disabled={!p.url}><Icon name="code" size={19} /></button>
    <button class="ghost ic" title="Open in your browser" onclick={() => p.url && openURL(p.url)} disabled={!p.url}><Icon name="external" size={19} /></button>
  </div>
  {#if p.error}<div class="err">{p.error}</div>{/if}
  <div class="slot" bind:this={slot}>
    {#if !api.nativePane}
      <div class="note faint">The Browser shows pages in moa's own window, not in a web browser tab.</div>
    {:else if !p.url}
      <!-- A dev server the session starts opens here by itself. -->
      <div class="note empty">
        <Icon name="globe" size={30} />
        <div class="t">Browse the web</div>
        <div class="faint">Type a URL to open a site.</div>
      </div>
    {:else if p.loadError}
      <div class="note empty">
        <Icon name="globe-off" size={30} />
        <div class="t"><b>{failedHost}</b></div>
        <div>This site can't be reached</div>
        <div class="code">{p.loadError.code}</div>
      </div>
    {:else if covered}
      <div class="note faint">The page is behind moa's menu.</div>
    {/if}
  </div>
</div>

<style>
  .pane { flex: none; display: flex; flex-direction: column; min-width: 280px; max-width: 75%; border-left: 1px solid var(--border); background: var(--work-bg); }
  /* Opaque: the glass themes' work background lets what it covers show through. */
  .pane.full { position: absolute; inset: 0; z-index: 6; max-width: none; border-left: 0; background: var(--bg); }
  .bar { display: flex; align-items: center; gap: 4px; padding: 8px 8px 6px; }
  .bar.second { padding-top: 0; padding-bottom: 8px; border-bottom: 1px solid var(--border); flex-wrap: wrap; }
  .ic { display: flex; align-items: center; justify-content: center; gap: 3px; min-width: 34px; height: 34px; padding: 0 7px; border: 0; border-radius: 7px; color: var(--text-2); }
  .ic:hover:not(:disabled) { color: var(--text); background: var(--bg-3); }
  .ic.on { color: var(--accent); background: var(--bg-3); }
  .ic.bad { color: var(--danger); }
  .n { font-size: 11px; font-weight: 700; }
  .addr { flex: 1; min-width: 0; display: flex; margin: 0 2px; }
  .addr input { flex: 1; min-width: 0; height: 34px; padding: 0 14px; font-size: 13.5px; border-radius: 999px; }
  .keep { display: flex; align-items: center; gap: 5px; font-size: 13px; color: var(--text-2); margin-left: 6px; }
  .grow { flex: 1; }
  .small { font-size: 13px; padding: 0 6px; }
  .vp { font-size: 12px; color: var(--text-2); padding: 0 4px; white-space: nowrap; font-variant-numeric: tabular-nums; }
  .err { font-size: 12px; color: var(--danger); padding: 4px 10px; border-bottom: 1px solid var(--border); }
  .slot { flex: 1; min-height: 0; position: relative; }
  .note { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; text-align: center; padding: 24px; font-size: 13px; line-height: 1.5; }
  .empty { flex-direction: column; gap: 6px; color: var(--text-3); }
  .empty .t { margin-top: 8px; font-size: 14px; color: var(--text); }
  .empty .code { font-size: 11px; letter-spacing: 0.02em; color: var(--text-3); }
  .con { position: relative; display: flex; }
  .console {
    position: absolute; right: 0; top: calc(100% + 4px); z-index: 40; width: 380px; max-width: 80vw;
    background: var(--pop-bg); backdrop-filter: var(--pop-blur); border: 1px solid var(--pop-border); border-radius: var(--pop-radius); box-shadow: var(--pop-shadow);
    display: flex; flex-direction: column;
  }
  .list { max-height: 280px; overflow: auto; padding: 6px; display: flex; flex-direction: column; gap: 4px; }
  .line { font-family: var(--mono, monospace); font-size: 11px; white-space: pre-wrap; word-break: break-word; color: var(--warning); padding: 3px 5px; border-radius: 4px; background: var(--bg-2); }
  .line.err { color: var(--danger); }
  .acts { display: flex; justify-content: flex-end; gap: 6px; padding: 6px; border-top: 1px solid var(--border); }
  .acts button { font-size: 12px; }
</style>
