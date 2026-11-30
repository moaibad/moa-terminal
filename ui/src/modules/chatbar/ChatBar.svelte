<script lang="ts">
  // The chat view's message box. It sends to the agent; while a question
  // card is open it sends a custom answer. When the agent waits on something
  // only its terminal shows, typing here could pick a menu's default option,
  // so it waits until that is answered in the terminal.
  import Icon from "../../core/ui/Icon.svelte";
  import { rpc } from "../../core/rpc";
  import type { Session } from "../../core/types";
  import { chats } from "../chat/store.svelte";
  import AttachButton from "../attachments/AttachButton.svelte";
  import AttachChips from "../attachments/AttachChips.svelte";
  import { attachmentsFor } from "../attachments/store.svelte";
  import ComposerMenu from "../commands/ComposerMenu.svelte";
  import EffortPicker from "../models/EffortPicker.svelte";
  import ModelPicker from "../models/ModelPicker.svelte";
  import ModePicker from "../permissions/ModePicker.svelte";
  import { askKind, inputBlock, pressEsc, prompts } from "../prompts/store.svelte";
  import { currentQuestion, isForm, typeAnswer } from "../prompts/form.svelte";
  import { profileById } from "../profiles/store.svelte";
  import { draftFor } from "./drafts";
  import { handedBack, takeHandedBack } from "./handback.svelte";
  import { post, sendErrors, setSendError } from "./outbox.svelte";
  import { untrack } from "svelte";

  // Keyed per session by the parent, so `session.id` never changes here.
  let { session }: { session: Session } = $props();

  // svelte-ignore state_referenced_locally
  const draft = draftFor(session.id);
  let text = $state(draft.text);
  // Kept per session: a message refused after the bar went away (Terminal
  // view, another tab) still says why when it is shown again.
  const error = $derived(sendErrors[session.id] ?? "");
  // The daemon refused because something else has the terminal's keyboard
  // (a panel like /usage, whose footer may be off the screen so no card
  // shows): offer to close it from here.
  const escHelps = $derived(/input box isn't on its screen|menu or dialog (is open|opened)/.test(error));

  async function closeWithEsc() {
    await pressEsc(session.id);
    setSendError(session.id, "");
    box?.focus();
  }
  let recall = -1;
  let box = $state<HTMLTextAreaElement>();
  let menu = $state<ComposerMenu>();
  let attach = $state<AttachButton>();

  $effect(() => {
    draft.text = text;
  });

  const running = $derived(session.state === "running");
  const profile = $derived(profileById(session.profileId));
  const name = $derived(profile?.name ?? session.provider);
  // Stop takes the send button's place only while the agent works and
  // nothing is typed (a typed message can still be sent; agents queue it).
  const busy = $derived(running && (chats[session.id]?.busy ?? false));
  // Attachments alone are a message too (an image with no words).
  const hasFiles = $derived(attachmentsFor(session.id).length > 0);
  const showStop = $derived(busy && !text.trim() && !hasFiles);
  const kind = $derived(askKind(session.id));
  // Not the card: a dismissed card still leaves its menu on screen.
  const block = $derived(inputBlock(session.id));
  const question = $derived(kind === "question" ? prompts[session.id]?.structured[0] : undefined);
  // A form takes typed text for the question on screen, when that one does.
  const formQ = $derived(isForm(question) ? currentQuestion(session.id, question) : undefined);
  const allowText = $derived(formQ ? formQ.allowText : !!question?.allowText);
  const canType = $derived(running && !block && !(question && !allowText));
  const placeholder = $derived(
    !running
      ? "Session has ended"
      : block === "menu"
        ? kind === "menu"
          ? "Pick an option above"
          : "A menu is open in the terminal: answer it there first"
        : block === "waiting"
          ? "Answer in the terminal first"
          : question
            ? allowText
              ? formQ?.multiple
                ? "Pick options above, or type another answer"
                : "Pick an option above or type your own answer"
              : "Pick an option above"
            : profile?.capabilities.commands
              ? `Message ${name}, / for commands, @ for files`
              : `Message ${name}, @ for files`,
  );

  // Messages go out one at a time, in order (outbox.svelte.ts), and the box
  // is free again the moment Enter is pressed. Before, a message typed while
  // the previous one was still going out had its Enter ignored and was then
  // wiped when the box cleared: it was lost without a trace (seen end to end).
  function send() {
    const t = text.trim();
    // Attached files go into a message as paths, never into a question's
    // typed answer.
    const q = question;
    const files = q ? [] : (attach?.paths() ?? []);
    if ((!t && !files.length) || !canType) return;
    // A form's answer stays on the card until the whole form is sent.
    if (isForm(q)) {
      if (!t) return;
      typeAnswer(session.id, q, t);
      text = "";
      return;
    }
    if (!q && attach?.uploading()) {
      setSendError(session.id, "Wait until the attachments have uploaded");
      return;
    }
    setSendError(session.id, "");
    text = "";
    if (!q) attach?.take();
    if (t) draft.sent.push(t);
    recall = -1;
    post(session.id, t, files, q);
  }

  // Text that comes back (a message that didn't go out, with its
  // attachments as paths, or one picked for editing) goes ahead of anything
  // typed since.
  function putBack(back: string) {
    text = text.trim() ? `${back}\n${text}` : back;
  }

  $effect(() => {
    if (!handedBack[session.id]?.length) return;
    untrack(() => {
      const back = takeHandedBack(session.id);
      putBack(back.map((b) => b.text).join("\n"));
      if (back.some((b) => b.focus)) box?.focus();
    });
  });

  function stop() {
    void rpc.call("input.stop", { id: session.id }).catch(() => {});
  }

  function onkeydown(e: KeyboardEvent) {
    if (menu?.keydown(e)) return;
    if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
      e.preventDefault();
      send();
    } else if (e.key === "Escape" && !text && busy) {
      // Only while the agent works: Stop sends Esc, which on an idle TUI
      // could cancel a dialog the chat bar hasn't detected yet.
      stop();
    } else if (e.key === "ArrowUp" && !text && draft.sent.length) {
      e.preventDefault();
      recall = recall < 0 ? draft.sent.length - 1 : Math.max(0, recall - 1);
      text = draft.sent[recall];
    }
  }

</script>

<div class="bar">
  {#if error}
    <div class="err">
      {error}
      {#if escHelps}<button class="ghost esc" title="Press Esc in the terminal: closes a panel or cancels a menu" onclick={closeWithEsc}>Press Esc</button>{/if}
    </div>
  {/if}
  <div class="box" class:waiting={kind !== null || block !== null}>
    <ComposerMenu bind:this={menu} {session} bind:text {box} />
    <AttachChips {session} />
    <textarea
      bind:this={box}
      bind:value={text}
      rows="1"
      {onkeydown}
      onpaste={(e) => attach?.paste(e) && e.preventDefault()}
      ondrop={(e) => attach?.drop(e) && e.preventDefault()}
      disabled={!canType}
      {placeholder}
    ></textarea>
    <div class="row">
      <AttachButton bind:this={attach} {session} bind:text />
      {#if profile?.capabilities.models}<ModelPicker {session} /><EffortPicker {session} />{/if}
      {#if profile?.capabilities.permissions}<ModePicker {session} />{/if}
      <div class="btns">
        {#if showStop}
          <button class="primary" title="Stop (Esc)" onclick={stop}><Icon name="stop" size={13} /> Stop</button>
        {:else}
          <button class="primary" title="Send (Enter)" disabled={!canType || (!text.trim() && !hasFiles)} onclick={() => void send()}>
            <Icon name="send" size={14} />
          </button>
        {/if}
      </div>
    </div>
  </div>
</div>

<style>
  .bar { padding: 8px 14px 12px; flex: none; }
  /* A query container: the chips fit themselves to the box's width. */
  .box { container: chatbar / inline-size; position: relative; display: flex; flex-direction: column; gap: 4px; border: 1px solid var(--border-strong); border-radius: 12px; padding: 8px 6px 6px 10px; background: var(--input-bg); max-width: 860px; margin: 0 auto; }
  .row { display: flex; align-items: center; gap: 8px; margin-left: -6px; min-width: 0; }
  .box.waiting { border-color: var(--warning); }
  /* field-sizing grows the box with its text and re-fits on resize (a
     height measured once went stale when the window was resized). */
  textarea { flex: 1; resize: none; border: 0; background: transparent; padding: 4px 0; line-height: 1.45; max-height: 220px; field-sizing: content; }
  textarea:focus { border: 0; }
  .btns { display: flex; gap: 4px; margin-left: auto; flex: none; }
  .btns button { display: flex; align-items: center; gap: 4px; padding: 4px 8px; }
  .err { color: var(--danger); font-size: 12px; max-width: 860px; margin: 0 auto 4px; }
  .err .esc { font-size: 12px; padding: 1px 8px; margin-left: 6px; color: var(--text); }
</style>
