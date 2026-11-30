# IDEAS.md

Ideas that are **not** being built yet. Write them down here first; don't implement them right away.

## Features
- Session status indicator (working / needs input / done) + OS notifications
- Quick-action buttons from config (check GPU, kill processes, …) with confirmation
- Remember open tabs across reboots
- Light theme
- Search in the terminal (`search` addon) with a shortcut that doesn't clash with TUIs
- Tray icon
- Auto-update
- CLI `cmd/moa_cli` (built on `client/`): `moa list`, `moa new <project>`
- opencode / 9router usage (the dashboard API needs a login and is undocumented)
- `generic` provider from config (any CLI, no code)
- CI builds (Windows + macOS) and signed, notarised macOS releases

## Telling agy about moa's agent kit (researched 2026-11-30, not built)

agy is the one provider left blind to `moa_daemon browser` (see `core/agentkit`, PLAN 6c). Its docs were read end to end; the findings:

- **No flag.** agy's full flag list has nothing like `--append-system-prompt[-file]`, `--system-prompt` or `--instructions`. google-antigravity/antigravity-cli#892 asks for exactly that — `--append-system-prompt`, `--append-system-prompt-file`, or an `AGY_APPEND_RULES` env var — and names our case (a wrapper that owns argv and env and wants to write nothing to disk). Open, assigned to a maintainer, no PR. Its sibling #50 asks to *replace* the system prompt instead, which is not what moa wants.
- **No setting.** `~/.gemini/antigravity-cli/settings.json` (the file moa already passes as `--settings`) has no key naming an extra context or instructions file. Its `hooks` key exists but is never loaded.
- **No env var.** The documented ones are `AGY_CLI_HIDE_LOGO`, `GEMINI_API_KEY` and `GOOGLE_GEMINI_BASE_URL`; none relocates agy's config folder or supplies a system prompt file.
- **Rules** come from `AGENTS.md` / `GEMINI.md` / `.agents/rules/*.md` in the workspace folder and its parents, and from `~/.gemini/config/` — never from a path moa owns.
- **`--add-dir` is still out.** A folder added that way is a workspace folder and would contribute its own rules, but agy files the conversation under the alphabetically first workspace, and a `~/.moa/…` path always sorts before a project path. That is the same bug that kept the attachments folder out (see section 4 of PLAN.md).

So every route needs one file in `~/.gemini/config/`, outside `~/.moa`. The least bad is a **SessionStart hook**:

```jsonc
// ~/.gemini/config/hooks.json — moa adds only its own key
{"moa": {"SessionStart": [{"type": "command", "command": "<moa_daemon> agy-hook"}]}}
```

`moa_daemon agy-hook` prints `{"injectSteps":[{"systemMessage":{"systemMessage":"<the kit>"}}]}` — agy's documented way to put an out-of-band system instruction into a session. It beats a `rules.json` pointer because it is **conditional**: the subcommand returns nothing when `MOA_SESSION_ID` is unset, so agy sessions started outside moa are untouched. `cmd/moa_daemon/ingest.go` already does exactly that check, and the kit is static, so the subcommand can render it without calling the daemon.

If #892 lands, drop all of this: it becomes the same three lines in `core/providers/agy/launch.go` that claude already has, with nothing written outside `~/.moa`. Worth re-checking before building the hook.

Open before building: whether agy's hook process inherits the tab's environment (`MOA_SESSION_ID`); if not, fall back to `workspacePaths` on the hook's stdin. And it needs a per-user opt-in plus a clean way to remove the key again, because moa writing outside `~/.moa` is a first.

## Chat view ideas
- Switch the permission mode without a restart (Shift+Tab, checked on screen)
- Plugin commands (claude) in the "/" menu
- Fold a turn's steps into one line ("Worked for 12s · 4 tools · 2 files edited") with the answer under it
- "Your messages" outline beside the conversation
- Edit a sent message (rewind)

## Follow-ups from V0
- Better "waiting for input" detection for agy (today: bottom-of-screen markers)
- Structured prompts for claude permission requests (when `skipPermissions: false`) and plan approval — verify the key mapping first
- AskUserQuestion with several questions / multi-select as a structured prompt
- Window RAM (~230 MB private, mostly WebView2): drop xterm instances of tabs not viewed for a while, or a native Go UI later
- JS bundle ~720 KB: split highlight.js / xterm-webgl with dynamic imports
