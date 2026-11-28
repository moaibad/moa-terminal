<script lang="ts">
  // Where you are, in the title bar: the active tab's project › conversation,
  // with its agent, model and state.
  import Icon from "../../core/ui/Icon.svelte";
  import ProviderLogo from "../../core/ui/ProviderLogo.svelte";
  import { chats } from "../chat/store.svelte";
  import { modelLabel } from "../models/store.svelte";
  import { config, profileById } from "../profiles/store.svelte";
  import { askKind } from "../prompts/store.svelte";
  import { activeSession, HOME_PROJECT } from "./store.svelte";

  const s = $derived(activeSession());
  const project = $derived(s ? config.snap?.projects.find((p) => p.id === s.projectId) : undefined);
  const projectName = $derived(s ? (project?.name ?? (s.projectId === HOME_PROJECT ? "Home" : "No project")) : "");
  const shell = $derived(s?.provider === "shell");
  const title = $derived(s ? (shell ? "Terminal" : s.name || s.title) : "");
  const model = $derived(s && !shell ? modelLabel(s.profileId, s.model ?? "", s.modelName) : "");
  // What the agent is doing. "working" only shows when the chat stream says
  // so; a tab only ever seen in Terminal has no such signal.
  const status = $derived.by(() => {
    if (!s) return "";
    if (s.state === "exited") return "exited";
    if (askKind(s.id)) return "needs you";
    if (chats[s.id]?.busy) return "working";
    return "";
  });
</script>

{#if s}
  <span class="divider"></span>
  <nav class="crumbs" aria-label="Location">
    <span class="project" class:scratch={project?.scratch} title={project?.dir ?? ""}>{projectName}</span>
    <Icon name="chevron-right" size={12} />
    <span class="session" title={s.title}>
      <ProviderLogo provider={s.provider} size={13} title={profileById(s.profileId)?.name ?? ""} />
      <span class="name">{title}</span>
    </span>
    {#if model || status}
      <span class="meta">{[model, status].filter(Boolean).join(" · ")}</span>
    {/if}
  </nav>
{/if}

<style>
  .divider { flex: none; width: 1px; height: 18px; background: var(--border-strong); margin: 0 2px; }
  .crumbs { display: flex; align-items: center; gap: 6px; min-width: 0; font-size: 13px; color: var(--text-3); }
  .project { color: var(--text-2); white-space: nowrap; }
  .scratch { font-style: italic; }
  .session { display: flex; align-items: center; gap: 7px; min-width: 0; color: var(--text); font-weight: 600; }
  .name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 320px; }
  .meta { font-size: 12px; color: var(--text-3); white-space: nowrap; }
</style>
