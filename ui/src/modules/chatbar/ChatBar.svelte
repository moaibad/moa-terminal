<script lang="ts">
  // The one and only input. Normally it sends a message to the agent. While
  // a structured question is open it sends a custom answer; while a TUI menu
  // is waiting it types the text as-is followed by Enter.
  import Icon from "../../core/ui/Icon.svelte";
  import { rpc } from "../../core/rpc";
  import type { Session } from "../../core/types";
  import { answer, popupKind, prompts, toggleKeys } from "../prompts/store.svelte";
  import { profileById } from "../profiles/store.svelte";
  import { terminals } from "../terminal/terminal";

  let { session }: { session: Session } = $props();

  let text = $state("");
  let error = $state("");
  let sent: string[] = [];
  let recall = -1;
  let box = $state<HTMLTextAreaElement>();

  const running = $derived(session.state === "running");
  const name = $derived(profileById(session.profileId)?.name ?? session.provider);
  const kind = $derived(popupKind(session.id));
  const question = $derived(kind === "structured" ? prompts[session.id]?.structured[0] : undefined);
  const placeholder = $derived(
    !running
      ? "Session has ended"
      : question
        ? question.allowText
          ? "Pick an option above or type your own answer"
          : "Pick an option above"
        : kind === "keys"
          ? "Type a reply (sent as typed, then Enter)"
          : `Message ${name}`,
  );
  const canType = $derived(running && !(question && !question.allowText));

  async function send() {
    const t = text.trim();
    if (!t || !canType) return;
    error = "";
    try {
      if (question) {
        await answer(session.id, question, "", t);
      } else if (kind === "keys") {
        // A TUI menu or prompt: plain keystrokes, not a pasted message.
        terminals.ensure(session.id).stream.write(t + "\r");
      } else {
        await rpc.call("input.text", { sessionId: session.id, text: t });
      }
      sent.push(t);
      recall = -1;
      text = "";
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  function stop() {
    void rpc.call("input.stop", { id: session.id }).catch(() => {});
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
      e.preventDefault();
      void send();
    } else if (e.key === "Escape" && !text) {
      stop();
    } else if (e.key === "ArrowUp" && !text && sent.length) {
      e.preventDefault();
      recall = recall < 0 ? sent.length - 1 : Math.max(0, recall - 1);
      text = sent[recall];
    }
  }

  // Grow with content up to a limit.
  $effect(() => {
    void text;
    if (!box) return;
    box.style.height = "auto";
    box.style.height = Math.min(220, box.scrollHeight) + "px";
  });
</script>

<div class="bar">
  {#if error}<div class="err">{error}</div>{/if}
  <div class="box" class:waiting={kind !== null}>
    <textarea bind:this={box} bind:value={text} rows="1" {onkeydown} disabled={!canType} {placeholder}></textarea>
    <div class="btns">
      <button class="ghost" title="Keys (↑ ↓ Enter Esc numbers)" disabled={!running} class:on={kind === "keys"} onclick={() => toggleKeys(session.id)}>
        <Icon name="keyboard" size={15} />
      </button>
      <button title="Stop (Esc)" disabled={!running} onclick={stop}><Icon name="stop" size={13} /> Stop</button>
      <button class="primary" title="Send (Enter)" disabled={!canType || !text.trim()} onclick={() => void send()}>
        <Icon name="send" size={14} />
      </button>
    </div>
  </div>
</div>

<style>
  .bar { padding: 8px 14px 12px; flex: none; }
  .box { display: flex; align-items: flex-end; gap: 8px; border: 1px solid var(--border-strong); border-radius: 10px; padding: 6px 6px 6px 10px; background: var(--bg-1); max-width: 860px; margin: 0 auto; }
  .box.waiting { border-color: var(--warning); }
  textarea { flex: 1; resize: none; border: 0; background: transparent; padding: 4px 0; line-height: 1.45; max-height: 220px; }
  textarea:focus { border: 0; }
  .btns { display: flex; gap: 4px; }
  .btns button { display: flex; align-items: center; gap: 4px; padding: 4px 8px; }
  .on { background: var(--bg-3); }
  .err { color: var(--danger); font-size: 12px; max-width: 860px; margin: 0 auto 4px; }
</style>
