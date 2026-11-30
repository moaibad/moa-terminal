<script lang="ts">
  // Settings → Discord presence: what moa shows on the user's Discord
  // profile. Every change is saved at once; the preview is the daemon's,
  // so it is exactly what friends see.
  import Dialog from "../../core/ui/Dialog.svelte";
  import Icon from "../../core/ui/Icon.svelte";
  import MoaMark from "../../core/ui/MoaMark.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import { config } from "../profiles/store.svelte";
  import { buttonSlots, elapsed, offsetMinutes, offsetParts, sessionCount, statusText, type DiscordSettings, type DiscordShow } from "./presence";
  import { discord, saveDiscord } from "./store.svelte";

  let { onclose }: { onclose: () => void } = $props();

  const snap = $derived(discord.snap);
  const settings = $derived(snap?.settings);
  const preview = $derived(snap?.preview ?? null);
  const status = $derived(snap ? statusText(snap.status) : { text: "Loading…", tone: "idle" as const });
  const projects = $derived((config.snap?.projects ?? []).filter((p) => !p.scratch));

  let slots = $state(buttonSlots([]));
  let count = $state(1);
  let offH = $state(0);
  let offM = $state(0);
  let error = $state("");
  let now = $state(Date.now());

  // The button fields are the dialog's own until saved: filled once, so a
  // push from the daemon does not overwrite what is being typed.
  let filled = false;
  $effect(() => {
    if (settings && !filled) {
      slots = buttonSlots(settings.buttons);
      count = settings.sessionCount || 1;
      ({ h: offH, m: offM } = offsetParts(settings.elapsedOffset));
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

  function toggleHidden(id: string, hidden: boolean) {
    const rest = (settings?.hiddenProjects ?? []).filter((p) => p !== id);
    void save({ hiddenProjects: hidden ? [...rest, id] : rest });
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

  const modelPlaces: { id: "" | "status"; label: string }[] = [
    { id: "status", label: "In the status line" },
    { id: "", label: "On the logo (hover)" },
  ];
  const sessionModes: { id: "" | "fixed" | "hidden"; label: string }[] = [
    { id: "", label: "Real number" },
    { id: "fixed", label: "Custom" },
    { id: "hidden", label: "Hidden" },
  ];

  const shows: { id: DiscordShow; label: string }[] = [
    { id: "project", label: "Project name" },
    { id: "title", label: "Conversation title" },
    { id: "none", label: "Nothing" },
  ];
</script>

<Dialog title="Discord presence" {onclose} wide>
  {#if settings}
    <div class="grid">
      <div class="col">
        <label class="row switch">
          <input type="checkbox" checked={settings.enabled} onchange={(e) => save({ enabled: e.currentTarget.checked })} />
          <span>Show what moa is doing on my Discord profile</span>
        </label>
        <p class="status {status.tone}"><span class="dot"></span>{status.text}</p>

        <div class="group">
          <div class="label">A session shows its</div>
          <div class="seg" role="radiogroup" aria-label="What a session shows">
            {#each shows as s (s.id)}
              <button class="ghost" role="radio" aria-checked={settings.show === s.id} class:on={settings.show === s.id} onclick={() => save({ show: s.id })}>{s.label}</button>
            {/each}
          </div>
          <label class="row"><input type="checkbox" checked={!settings.hideState} onchange={(e) => save({ hideState: !e.currentTarget.checked })} /> What the agent is doing (working, waiting for you)</label>
          <label class="row"><input type="checkbox" checked={!settings.hideModel} onchange={(e) => save({ hideModel: !e.currentTarget.checked })} /> The model</label>
          {#if !settings.hideModel}
            <div class="seg sub" role="radiogroup" aria-label="Where the model shows">
              {#each modelPlaces as m (m.id)}
                <button class="ghost" role="radio" aria-checked={(settings.modelIn ?? "") === m.id} class:on={(settings.modelIn ?? "") === m.id} onclick={() => save({ modelIn: m.id })}>{m.label}</button>
              {/each}
            </div>
          {/if}
        </div>

        <div class="group">
          <div class="label">Sessions and timer</div>
          <div class="field">
            <span class="fname">Sessions</span>
            <div class="seg" role="radiogroup" aria-label="How many sessions it says">
              {#each sessionModes as m (m.id)}
                <button class="ghost" role="radio" aria-checked={(settings.sessions ?? "") === m.id} class:on={(settings.sessions ?? "") === m.id}
                  onclick={() => (m.id === "fixed" ? saveCount() : save({ sessions: m.id }))}>{m.label}</button>
              {/each}
            </div>
          </div>
          {#if settings.sessions === "fixed"}
            <div class="field indent">
              <span class="unit">Show</span>
              <input class="num" type="number" min="1" max="999" bind:value={count} onchange={saveCount} aria-label="Number of sessions to show" />
              <span class="unit">{count === 1 ? "session" : "sessions"}</span>
            </div>
          {/if}
          <div class="field">
            <span class="fname">Timer</span>
            <input class="num" type="number" min="0" max="999" bind:value={offH} onchange={saveOffset} aria-label="Hours already elapsed" /><span class="unit">h</span>
            <input class="num" type="number" min="0" max="59" bind:value={offM} onchange={saveOffset} aria-label="Minutes already elapsed" /><span class="unit">m</span>
          </div>
          <div class="faint hint indent">Already elapsed when the first session starts.</div>
        </div>

        {#if projects.length}
          <div class="group">
            <div class="label">Never name these projects</div>
            <div class="projects">
              {#each projects as p (p.id)}
                <label class="row"><input type="checkbox" checked={settings.hiddenProjects.includes(p.id)} onchange={(e) => toggleHidden(p.id, e.currentTarget.checked)} /> {p.name}</label>
              {/each}
            </div>
          </div>
        {/if}

        <div class="group">
          <div class="label">Buttons</div>
          {#each slots as b, i (i)}
            <div class="btnrow">
              <input class="lbl" placeholder="Label" maxlength="32" bind:value={b.label} onchange={() => save({ buttons: slots })} aria-label={`Button ${i + 1} label`} />
              <input placeholder="https://…" bind:value={b.url} onchange={() => save({ buttons: slots })} aria-label={`Button ${i + 1} link`} spellcheck="false" />
            </div>
          {/each}
        </div>
        {#if error}<p class="err">{error}</p>{/if}
      </div>

      <div class="col">
        <div class="label">Friends see</div>
        <div class="card" class:dim={!settings.enabled}>
          <div class="kind">Playing</div>
          {#if preview}
            <div class="act">
              <div class="art">
                <div class="large"><MoaMark size={48} /></div>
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
            </div>
            {#each preview.buttons ?? [] as b (b.label + b.url)}
              <div class="pbtn">{b.label}</div>
            {/each}
            {#if preview.smallText}<div class="tip faint">Small image: {preview.smallText}</div>{/if}
          {:else}
            <p class="empty faint">Nothing: no session is running, so moa shows nothing.</p>
          {/if}
        </div>
        {#if !settings.enabled}<p class="faint note">Off. Turn it on to show this.</p>{/if}
      </div>
    </div>
  {:else}
    <p class="faint">Connecting to the daemon…</p>
  {/if}

  {#snippet actions()}
    <button class="primary" onclick={onclose}>Done</button>
  {/snippet}
</Dialog>

<style>
  .grid { display: grid; grid-template-columns: minmax(0, 1fr) 236px; gap: 18px; color: var(--text); }
  @media (max-width: 620px) { .grid { grid-template-columns: 1fr; } }
  .col { display: flex; flex-direction: column; gap: 10px; min-width: 0; }
  .row { display: flex; align-items: center; gap: 8px; cursor: pointer; }
  .switch { font-weight: 500; }
  .label { font-size: 11px; font-weight: 600; letter-spacing: 0.04em; text-transform: uppercase; color: var(--text-3); }
  .group { display: flex; flex-direction: column; gap: 7px; padding-top: 10px; border-top: 1px solid var(--border); }
  .status { display: flex; align-items: center; gap: 7px; margin: 0; font-size: 12px; color: var(--text-2); }
  .dot { width: 7px; height: 7px; border-radius: 50%; background: var(--text-3); flex: none; }
  .status.ok .dot { background: var(--success); }
  .status.warn .dot { background: var(--warning); }
  .seg { display: flex; gap: 2px; padding: 2px; border: 1px solid var(--border); border-radius: 9px; align-self: flex-start; }
  .seg button { padding: 4px 10px; border-radius: 7px; font-size: 12px; color: var(--text-2); }
  .seg button.on { background: var(--bg-3); color: var(--text); }
  .seg.sub { margin-left: 24px; }
  .field { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
  .fname { width: 64px; font-size: 13px; color: var(--text-2); }
  .num { width: 58px; padding: 4px 6px; font-variant-numeric: tabular-nums; }
  .unit { font-size: 12px; color: var(--text-3); margin-right: 4px; }
  /* Lined up with the controls, past the name column: .fname and its gap. */
  .indent { margin-left: 70px; }
  .hint { font-size: 11px; }
  .projects { display: flex; flex-direction: column; gap: 5px; max-height: 120px; overflow: auto; }
  .btnrow { display: grid; grid-template-columns: 110px minmax(0, 1fr); gap: 6px; }
  .btnrow input { min-width: 0; }
  .err { margin: 0; color: var(--danger); font-size: 12px; }

  .card { display: flex; flex-direction: column; gap: 8px; padding: 12px; border-radius: 10px; background: var(--bg-2); border: 1px solid var(--border); }
  .card.dim { opacity: 0.55; }
  .kind { font-size: 11px; font-weight: 600; color: var(--text-2); }
  .act { display: flex; gap: 10px; align-items: flex-start; }
  .art { position: relative; flex: none; }
  .large { width: 60px; height: 60px; border-radius: 10px; background: #15171c; display: flex; align-items: center; justify-content: center; }
  .small {
    position: absolute; right: -5px; bottom: -5px; width: 20px; height: 20px; border-radius: 50%;
    display: flex; align-items: center; justify-content: center; background: #15171c; color: #eef0f4; border: 2px solid var(--bg-2);
  }
  .lines { display: flex; flex-direction: column; gap: 1px; min-width: 0; font-size: 12px; }
  .name { font-weight: 600; font-size: 13px; }
  .line { color: var(--text-2); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .time { font-variant-numeric: tabular-nums; }
  .pbtn { padding: 5px 8px; border-radius: 6px; text-align: center; font-size: 12px; font-weight: 500; background: var(--bg-3); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .tip { font-size: 11px; }
  .empty { margin: 0; font-size: 12px; }
  .note { margin: 0; font-size: 11px; }
</style>
