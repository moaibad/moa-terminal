# Findings that shaped the design

What spikes and bugs showed, and what moa does because of it. Read it before changing the behaviour a row explains.

| | Finding |
|---|---|
| S1 | go-pty/ConPTY runs all three CLIs. npm shims for claude/opencode point to native `.exe` files. Bracketed paste + `\r` submits a chat message. |
| S2 | `opencode --port N` in the TUI serves the same API as `opencode serve`. |
| S3 | ACP `session/load` works while agy's TUI holds the session, **but** a long-lived `agy acp` caches loaded sessions and never sees new turns (→ one-shot process per load), and `session/close` **cancels the running turn** (`ForceStopCascadeTree`) — never send it. Killing the ACP process is safe. |
| S4 | `--settings <file>` enables statusLine and hooks. Inherited `CLAUDE_*` / `ANTHROPIC_*` variables stop claude from writing its transcript → sessions always get a clean environment. |
| S5 | `OPENCODE_CONFIG_CONTENT` is merged with the user's opencode config. |
| S6 | In AskUserQuestion, pressing digit N picks option N. claude writes the tool call to the transcript only **after** it is answered → pending questions come from the `PreToolUse` hook. Custom answers need pauses between the "Type something" digit, the text and Enter. |
| UX | claude's `/model` menu says "Enter to save", which the old "Enter to confirm/select" marker missed: a message typed into it saved a model setting to `~/.claude/settings.json` (seen in an E2E test, 2026-11-28) → the "Enter to <verb>" marker, and the daemon's own screen check before `input.text`. |
| UX | A terminal window flashed up at random, even with no tab open (traced 2026-11-29 by logging new windows and processes): agy's update check runs agy again with a console of its own, which Windows hands to the default terminal (Windows Terminal). Every agy moa starts (tabs and helpers) gets `AGY_CLI_DISABLE_AUTO_UPDATE=true` (agy ignores `1`); the user updates with `agy update`, and a profile's `env` can turn the check back on. |
| UX | Sending text + Enter while a TUI menu is open selects the default option (it accepted agy's folder trust during a test) → the strip/keys flow and bottom-line detection. moa never answers bypass/trust dialogs itself. |
| UX | opencode's question tool never showed as a card (2026-11-30): its pending question was listed only by `GET /question`, while `/api/session/{id}/question`, the one moa read, stayed empty (opencode 1.19.6, checked with a scratch TUI asking "red or blue"). moa reads both now and answers where the request was listed. |
