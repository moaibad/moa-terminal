<script lang="ts">
  // Settings → Discord presence: what moa shows on the user's Discord
  // profile. The preview sits on top and stays there while the settings
  // scroll under it; each row is one thing, named on the left. Every change
  // is saved at once, and the preview is the daemon's own, so it is exactly
  // what friends see.
  import Dialog from "../../core/ui/Dialog.svelte";
  import Icon from "../../core/ui/Icon.svelte";
  import MoaMark from "../../core/ui/MoaMark.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import Select from "../../core/ui/Select.svelte";
  import { config } from "../profiles/store.svelte";
  import { buttonSlots, elapsed, harnessNames, offsetMinutes, offsetParts, sessionCount, statusText, type DiscordProvider, type DiscordSettings, type DiscordShow } from "./presence";
  import { discord, saveDiscord } from "./store.svelte";

  let { onclose }: { onclose: () => void } = $props();

  const snap = $derived(discord.snap);
  const settings = $derived(snap?.settings);
  const preview = $derived(snap?.preview ?? null);
  const status = $derived(snap ? statusText(snap.status) : { text: "Loading…", tone: "idle" as const });
  const projects = $derived((config.snap?.projects ?? []).filter((p) => !p.scratch));

  // Typed fields are the dialog's own until saved: filled once, so a push
  // from the daemon does not overwrite what is being typed.
  let slots = $state(buttonSlots([]));
  let count = $state(1);
  let offH = $state(0);
  let offM = $state(0);
  let modelName = $state("");
  let harnessName = $state("");
  let detailsText = $state("");
  let error = $state("");
  let now = $state(Date.now());

  let filled = false;
  $effect(() => {
    if (settings && !filled) {
      slots = buttonSlots(settings.buttons);
      count = settings.sessionCount || 1;
      ({ h: offH, m: offM } = offsetParts(settings.elapsedOffset));
      modelName = settings.modelName ?? "";
      harnessName = settings.harnessName ?? "";
      detailsText = settings.detailsText ?? "";
      filled = true;
    }
  });

  $effect(() => {
    const t = setInterval(() => (now = Date.now()), 1000);
    return () => clearInterval(t);
  });

  // Each save carries the ones before it and goes out after them: built
  // from the last snapshot alone, a second click before the first came
  // back sent the old value of the first and undid it (seen in testing).
  let unsaved: DiscordSettings | null = null;
  let queue: Promise<unknown> = Promise.resolve();
  function save(change: Partial<DiscordSettings>) {
    if (!settings) return;
    error = "";
    const next = { ...(unsaved ?? settings), ...change };
    unsaved = next;
    queue = queue.then(async () => {
      try {
        await saveDiscord(next);
      } catch (e) {
        error = e instanceof Error ? e.message : String(e);
      } finally {
        if (unsaved === next) unsaved = null;
      }
    });
  }

  function toggleHidden(id: string) {
    const list = settings?.hiddenProjects ?? [];
    void save({ hiddenProjects: list.includes(id) ? list.filter((p) => p !== id) : [...list, id] });
  }

  function saveCount() {
    count = sessionCount(count);
    void save({ sessions: "fixed", sessionCount: count });
  }

  function saveOffset() {
    const total = offsetMinutes(offH, offM);
    ({ h: offH, m: offM } = offsetParts(total));
    void save({ elapsedOffset: total });
  }

  // The model's three places map onto two settings: hideModel and modelIn.
  type ModelPlace = "status" | "tooltip" | "hidden";
  const modelPlace = $derived<ModelPlace>(settings?.hideModel ? "hidden" : settings?.modelIn === "status" ? "status" : "tooltip");
  function setModelPlace(p: ModelPlace) {
    void save(p === "hidden" ? { hideModel: true } : { hideModel: false, modelIn: p === "status" ? "status" : "" });
  }

  const shows: { id: DiscordShow; label: string }[] = [
    { id: "project", label: "Project name" },
    { id: "title", label: "Conversation title" },
    { id: "custom", label: "Custom" },
    { id: "none", label: "Nothing" },
  ];
  const places: { id: "status" | "" | "hidden"; label: string }[] = [
    { id: "status", label: "Status line" },
    { id: "", label: "Logo tooltip" },
    { id: "hidden", label: "Hidden" },
  ];
  const modelPlaces: { id: ModelPlace; label: string }[] = [
    { id: "status", label: "Status line" },
    { id: "tooltip", label: "Logo tooltip" },
    { id: "hidden", label: "Hidden" },
  ];
  const sessionModes: { id: "" | "fixed" | "hidden"; label: string }[] = [
    { id: "", label: "Real number" },
    { id: "fixed", label: "Custom" },
    { id: "hidden", label: "Hidden" },
  ];
  const harnessOptions: { value: "" | DiscordProvider | "none"; label: string }[] = [
    { value: "", label: "The session's own" },
    ...(Object.entries(harnessNames) as [DiscordProvider, string][]).map(([value, label]) => ({ value, label })),
    { value: "none", label: "No logo" },
  ];
  const harness = $derived(settings?.provider ?? "");
  const harnessPlaceholder = $derived(harness && harness !== "none" ? harnessNames[harness] : "The harness's own name");
</script>

<Dialog title="Discord presence" {onclose} wide>
  {#if settings}
    <div class="top">
      <div class="head">
        <label class="switch">
          <input type="checkbox" role="switch" checked={settings.enabled} onchange={(e) => save({ enabled: e.currentTarget.checked })} />
          <span>Show what moa is doing on my Discord profile</span>
        </label>
        <span class="status {status.tone}"><span class="dot"></span>{status.text}</span>
      </div>

      <div class="card" class:dim={!settings.enabled}>
        <div class="kind">Playing</div>
        {#if preview}
          <div class="act">
            <div class="art">
              <div class="large"><MoaMark size={44} /></div>
              {#if preview.provider}
                <div class="small" title={preview.smallText}>
                  {#if preview.provider === "shell"}<Icon name="terminal" size={11} />{:else}<ProviderLogo provider={preview.provider} size={11} />{/if}
                </div>
              {/if}
            </div>
            <div class="lines">
              <div class="name">moa</div>
              {#if preview.details}<div class="line">{preview.details}</div>{/if}
              {#if preview.state}<div class="line">{preview.state}</div>{/if}
              {#if preview.start}<div class="line time">{elapsed(preview.start, now)} elapsed</div>{/if}
            </div>
            {#if preview.buttons?.length}
              <div class="pbtns">
                {#each preview.buttons as b (b.label + b.url)}<div class="pbtn">{b.label}</div>{/each}
              </div>
            {/if}
          </div>
          <div class="tip">
            {preview.smallText ? `On hover over the logo: ${preview.smallText}` : preview.provider ? "Nothing shows on hover over the logo." : "No logo, so nothing shows on hover."}
          </div>
        {:else}
          <p class="empty">Nothing shows: no session is running{settings.showIdle ? "" : ", and the presence is not kept while idle"}.</p>
        {/if}
      </div>
    </div>

    <div class="sections">
      <section>
        <h3>First line</h3>
        <div class="rows">
          <span class="name">Shows</span>
          <div class="seg" role="radiogroup" aria-label="What the first line shows">
            {#each shows as s (s.id)}
              <button class="ghost" role="radio" aria-checked={settings.show === s.id} class:on={settings.show === s.id} onclick={() => save({ show: s.id })}>{s.label}</button>
            {/each}
          </div>
          {#if settings.show === "custom"}
            <span class="name">Text</span>
            <input class="text" placeholder="Using moa" maxlength="128" bind:value={detailsText} onchange={() => save({ detailsText: detailsText.trim() })} aria-label="First line text" />
          {/if}
          {#if projects.length && (settings.show === "project" || settings.show === "title")}
            <span class="name">Never name</span>
            <div class="chips">
              {#each projects as p (p.id)}
                {@const hidden = settings.hiddenProjects.includes(p.id)}
                <button class="chip" class:on={hidden} aria-pressed={hidden} title={hidden ? "Never named: shows as “Using moa”" : "Click to never name it"} onclick={() => toggleHidden(p.id)}>
                  {#if hidden}<Icon name="check" size={11} />{/if}{p.name}
                </button>
              {/each}
            </div>
          {/if}
        </div>
      </section>

      <section>
        <h3>Status line</h3>
        <div class="rows">
          <span class="name">Agent state</span>
          <label class="switch">
            <input type="checkbox" role="switch" checked={!settings.hideState} onchange={(e) => save({ hideState: !e.currentTarget.checked })} />
            <span class="faint">Working, Waiting for you, Idle</span>
          </label>

          <span class="name">Harness</span>
          <div class="ctl">
            <Select value={harness} options={harnessOptions} onchange={(v) => save({ provider: v })} title="The harness, for its logo and name" />
            <div class="seg" role="radiogroup" aria-label="Where the harness is named">
              {#each places as p (p.id)}
                <button class="ghost" role="radio" aria-checked={(settings.harnessIn ?? "") === p.id} class:on={(settings.harnessIn ?? "") === p.id} onclick={() => save({ harnessIn: p.id })}>{p.label}</button>
              {/each}
            </div>
          </div>
          {#if settings.harnessIn !== "hidden"}
            <span class="name">Harness name</span>
            <input class="text" placeholder={harnessPlaceholder} maxlength="128" bind:value={harnessName} onchange={() => save({ harnessName: harnessName.trim() })} aria-label="Harness name" spellcheck="false" />
          {/if}

          <span class="name">Model</span>
          <div class="seg" role="radiogroup" aria-label="Where the model shows">
            {#each modelPlaces as p (p.id)}
              <button class="ghost" role="radio" aria-checked={modelPlace === p.id} class:on={modelPlace === p.id} onclick={() => setModelPlace(p.id)}>{p.label}</button>
            {/each}
          </div>
          {#if modelPlace !== "hidden"}
            <span class="name">Model name</span>
            <input class="text" placeholder="The session's model" maxlength="128" bind:value={modelName} onchange={() => save({ modelName: modelName.trim() })} aria-label="Model name" spellcheck="false" />
          {/if}

          <span class="name">Sessions</span>
          <div class="ctl">
            <div class="seg" role="radiogroup" aria-label="How many sessions it says">
              {#each sessionModes as m (m.id)}
                <button class="ghost" role="radio" aria-checked={(settings.sessions ?? "") === m.id} class:on={(settings.sessions ?? "") === m.id}
                  onclick={() => (m.id === "fixed" ? saveCount() : save({ sessions: m.id }))}>{m.label}</button>
              {/each}
            </div>
            {#if settings.sessions === "fixed"}
              <input class="num" type="number" min="1" max="999" bind:value={count} onchange={saveCount} aria-label="Number of sessions to show" />
            {/if}
          </div>
        </div>
      </section>

      <section>
        <h3>Timer</h3>
        <div class="rows">
          <span class="name">Already elapsed</span>
          <div class="ctl">
            <input class="num" type="number" min="0" max="999" bind:value={offH} onchange={saveOffset} aria-label="Hours already elapsed" /><span class="unit">h</span>
            <input class="num" type="number" min="0" max="59" bind:value={offM} onchange={saveOffset} aria-label="Minutes already elapsed" /><span class="unit">m</span>
          </div>
          <span class="name">With no session</span>
          <label class="switch">
            <input type="checkbox" role="switch" checked={!!settings.showIdle} onchange={(e) => save({ showIdle: e.currentTarget.checked })} />
            <span class="faint">Keep showing moa while its window is open</span>
          </label>
        </div>
        <p class="note">The timer counts from the oldest running session, or from when moa opened if none runs, plus the time above.</p>
      </section>

      <section>
        <h3>Buttons</h3>
        <div class="btns">
          {#each slots as b, i (i)}
            <input placeholder="Label" maxlength="32" bind:value={b.label} onchange={() => save({ buttons: slots })} aria-label={`Button ${i + 1} label`} />
            <input placeholder="https://…" bind:value={b.url} onchange={() => save({ buttons: slots })} aria-label={`Button ${i + 1} link`} spellcheck="false" />
          {/each}
        </div>
      </section>
      {#if error}<p class="err">{error}</p>{/if}
    </div>
  {:else}
    <p class="faint">Connecting to the daemon…</p>
  {/if}

  {#snippet actions()}
    <button class="primary" onclick={onclose}>Done</button>
  {/snippet}
</Dialog>

<style>
  /* The preview stays in view while the settings scroll under it. */
  .top { position: sticky; top: 0; z-index: 1; display: flex; flex-direction: column; gap: 10px; padding-bottom: 12px; background: var(--pop-bg); backdrop-filter: var(--pop-blur); color: var(--text); }
  .head { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
  .status { display: flex; align-items: center; gap: 7px; font-size: 12px; color: var(--text-2); }
  .dot { width: 7px; height: 7px; border-radius: 50%; background: var(--text-3); flex: none; }
  .status.ok .dot { background: var(--success); }
  .status.warn .dot { background: var(--warning); }

  /* A switch: a checkbox drawn as a track and a knob. */
  .switch { display: inline-flex; align-items: center; gap: 10px; cursor: pointer; font-weight: 500; color: var(--text); }
  .switch input { appearance: none; flex: none; width: 30px; height: 17px; margin: 0; padding: 0; border-radius: 999px; border: 1px solid var(--border-strong); background: var(--bg-3); position: relative; cursor: pointer; transition: background 0.15s, border-color 0.15s; }
  .switch input::after { content: ""; position: absolute; top: 2px; left: 2px; width: 11px; height: 11px; border-radius: 50%; background: var(--text-2); transition: transform 0.15s, background 0.15s; }
  .switch input:checked { background: var(--primary-bg); border-color: var(--primary-border); }
  .switch input:checked::after { transform: translateX(13px); background: var(--primary-fg); }
  .switch input:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
  .switch .faint { font-weight: 400; font-size: 12.5px; }

  /* One height whatever it shows, so the settings under it never jump
     while they are being clicked. */
  .card { display: flex; flex-direction: column; gap: 8px; padding: 12px; border-radius: 10px; background: var(--bg-2); border: 1px solid var(--border); height: 124px; box-sizing: border-box; overflow: hidden; }
  .card.dim { opacity: 0.55; }
  .kind { font-size: 11px; font-weight: 600; color: var(--text-2); }
  .act { display: flex; gap: 12px; align-items: center; flex: 1; min-height: 0; }
  .art { position: relative; flex: none; }
  .large { width: 56px; height: 56px; border-radius: 10px; background: #15171c; display: flex; align-items: center; justify-content: center; }
  .small {
    position: absolute; right: -5px; bottom: -5px; width: 20px; height: 20px; border-radius: 50%;
    display: flex; align-items: center; justify-content: center; background: #15171c; color: #eef0f4; border: 2px solid var(--bg-2);
  }
  .lines { display: flex; flex-direction: column; gap: 1px; min-width: 0; flex: 1; font-size: 12px; }
  .lines .name { font-weight: 600; font-size: 13px; color: var(--text); }
  .line { color: var(--text-2); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .time { font-variant-numeric: tabular-nums; }
  .pbtns { display: flex; flex-direction: column; gap: 4px; flex: none; width: 130px; }
  .pbtn { padding: 5px 8px; border-radius: 6px; text-align: center; font-size: 12px; font-weight: 500; background: var(--bg-3); color: var(--text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .tip { font-size: 11px; color: var(--text-3); }
  .empty { margin: auto 0; font-size: 12px; color: var(--text-3); }

  .sections { display: flex; flex-direction: column; color: var(--text); }
  section { padding: 12px 0; border-top: 1px solid var(--border); }
  h3 { margin: 0 0 10px; font-size: 11px; font-weight: 600; letter-spacing: 0.04em; text-transform: uppercase; color: var(--text-3); }
  /* Every setting is a row: its name on the left, its control on the right. */
  .rows { display: grid; grid-template-columns: 112px minmax(0, 1fr); gap: 10px 14px; align-items: center; }
  .rows > .name { font-size: 13px; color: var(--text-2); }
  .ctl { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; min-width: 0; }
  .seg { display: flex; gap: 2px; padding: 2px; border: 1px solid var(--border); border-radius: 9px; justify-self: start; }
  .seg button { padding: 4px 10px; border-radius: 7px; font-size: 12px; color: var(--text-2); white-space: nowrap; }
  .seg button:hover:not(.on) { background: var(--bg-2); color: var(--text); }
  .seg button.on { background: var(--bg-3); color: var(--text); }
  .chips { display: flex; flex-wrap: wrap; gap: 6px; }
  .chip { display: inline-flex; align-items: center; gap: 4px; padding: 3px 10px; border-radius: 999px; font-size: 12px; border: 1px solid var(--border); background: transparent; color: var(--text-2); }
  .chip:hover { background: var(--bg-2); color: var(--text); }
  .chip.on { background: var(--accent-bg); border-color: var(--border-strong); color: var(--text); }
  .text { width: 100%; max-width: 300px; }
  .num { width: 64px; padding: 4px 6px; font-variant-numeric: tabular-nums; }
  .unit { font-size: 12px; color: var(--text-3); margin: 0 6px 0 -2px; }
  .note { margin: 10px 0 0; font-size: 11.5px; color: var(--text-3); }
  .btns { display: grid; grid-template-columns: 140px minmax(0, 1fr); gap: 6px; }
  .btns input { min-width: 0; }
  .err { margin: 4px 0 0; color: var(--danger); font-size: 12px; }
  .faint { color: var(--text-3); }
</style>
