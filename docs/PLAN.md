# moa — Version 0 design (Windows, macOS)

> Status: **Version 0 is implemented** (2026-11-28). This document describes what was built and why. Ideas for later live in [IDEAS.md](../IDEAS.md); development rules in [AGENTS.md](../AGENTS.md).

## 1. Summary

`moa` is a lightweight personal desktop app that runs several CLI agent sessions (**claude, agy, opencode**) in tabs. Each tab shows a **Chat** view (formatted) or a **Terminal** view (xterm). There is **one input — the chat bar** — in both views. Sessions belong to a **Go daemon**, so they survive closing the window or updating the app.

### Locked decisions
| Topic | Decision |
|---|---|
| Target OS | **Windows 11 x64** and **macOS 11+** (arm64/amd64). OS-specific code lives in `*_windows.go` / `*_unix.go`; Linux is not a target but is not broken on purpose |
| Core | Go |
| Desktop shell | **Wails v3.1.x** (`wails3`; Homebrew installs it as `wails`), WebView2 on Windows, WKWebView on macOS |
| UI | **Svelte 5 (runes) + TypeScript + Vite**, no SvelteKit |
| Terminal | xterm.js: `@xterm/xterm`, `addon-fit`, `addon-webgl`, `addon-web-links` |
| Chat rendering | `marked` + `dompurify` + `highlight.js` |
| PTY | `github.com/aymanbagabas/go-pty` (ConPTY on Windows, a Unix PTY on macOS) |
| Transport | WebSocket on `127.0.0.1`, random port + token (`github.com/coder/websocket`) |
| Providers | claude, agy, opencode (opencode uses the user's own config, e.g. 9router) |
| Permissions | per-profile `skipPermissions`, **default true** |
| moa data | **everything under `~/.moa`**; moa never writes into project folders |
| Binaries | `moa.exe` + `moa_daemon.exe` on Windows; `moa.app` (with `moa` and `moa_daemon` inside `Contents/MacOS`) on macOS |
| Language | English everywhere in the product and docs |

## 2. Features (V0)

**Projects & sessions**
1. Project list in the sidebar, read from config (**starts empty**). **Add** opens a folder picker and writes the project to `config.json` (relative to `codeRoot` when inside it). **Open config folder** and **Reload config** are in the rail's settings menu. Projects whose folder is missing are flagged.
   - A built-in **No project** entry always sits on top: sessions without a project run in one fixed folder, `scratchDir` (default `~/.moa/scratch`), so trust prompts are answered once and their history stays together. Its id `_scratch` is reserved.
2. No global profile picker: the profile is chosen per session. **New ▾** on a project opens a menu of profiles (Claude / Antigravity / OpenCode).
3. No **Continue** button: continuing is clicking the newest conversation in the history. (`--continue` is still used to re-run an exited tab whose conversation id is unknown.)
4. **Sidebar: an icon rail plus a panel.** The rail has the sidebar toggle on top, a divider, then the buttons switching the panel between **Sessions** and **Projects** (the choice is remembered), and Theme and settings (config folder, reload) at the bottom. The usage block at the panel's foot folds to its header with a chevron (remembered). **Sessions** lists every conversation of every project and provider, newest first. Each row shows the provider's logo, the title, the project, the time, and a dot when it is open in a tab. It has a filter (instant on what is shown, then the daemon's filtered listing for older matches), 30 at a time with "Show more", and **New** (pick a project, then a provider). **Projects** is a tree (below). Loading lists show placeholder rows, not "Loading…". Closing the Add project folder picker is not an error (Wails reports "cancelled by user"). **Row actions** sit behind a **⋯** button (shown on hover) and the row's right click, which opens the same menu at the pointer. A project row offers **Open in Explorer** (by project id, so the window can only open folders the config lists), **New ▸** (a submenu: a session per profile, and a Terminal in the folder), and Delete project…. A conversation row offers Rename and Delete…. Several projects can be expanded at once, and which ones is remembered. **Delete project** (not "No project") asks first. The dialog shows the tabs it closes and, with a box ticked by default, every conversation of every provider in it, counted per provider, which are **deleted permanently**. Unticked, the conversations stay and come back if the folder is added again. The order is: close the tabs (one that won't close stops everything), delete the conversations (one that can't be, e.g. open in agy outside moa, is listed afterwards), then `config.removeProject` takes the entry out of config.json. The project's folder is never touched.
   **Projects tree**: a row per project (chevron, folder, name, how many tabs run; a warning when the folder is missing), one open at a time, plus Add and Collapse all. **+** on a project (on hover, always on the open one) lists the profiles to start a new session with. The open project shows its **history, every provider together** (last 10 + **Show all**, a dialog with a filter) under a guide line, newest first, each row with its provider's logo (one color, following the theme). Clicking one **resumes** it with that profile. Resuming a conversation that is already open focuses its tab. A provider whose listing fails is left out instead of hiding the rest.
   - **Rename** and **Delete** on hover, also for a conversation open in a tab. Delete asks for confirmation, and an open tab on that conversation is closed (its agent stopped) first, so the agent can't write it back. A rename of an open conversation goes through its tab, so the agent sees the new title too.
     - claude: an open, idle tab gets `/rename <title>` typed into it (confirmed from its output); otherwise, or when it is busy or shows a dialog, moa appends the same `custom-title` record `/rename` writes. Delete removes the transcript and its side folder.
     - opencode: rename via its API (`PATCH /session/{id}`): the open tab's `--port`, or a temporary `opencode serve`. Delete via `opencode session delete`.
     - agy: rename by typing `/rename <title>` into the TUI: the open tab (refused while it is busy or shows a menu/dialog), or a hidden `agy --resume <id>` that is stopped afterwards (print mode refuses `/rename`; it aborts if agy shows any dialog, and the conversation can't be resumed while it runs). The new title is checked afterwards. agy has no delete command, so delete removes the conversation's own files in `~/.gemini/antigravity-cli` (`conversations/<id>.db*`, `brain/<id>/`, `annotations/<id>.pbtxt`, `presence/<id>.lock`). Its shared indexes are left alone: `session/list` skips conversations whose database is gone. While an agy outside moa has the conversation open, Windows refuses the delete and nothing is touched.
   - **Tabs show the conversation's name** (the agent's title or the user's rename), refreshed every few seconds; the project · profile label stays in the tooltip.
5. **Usage left:** claude (5 hours + weekly) and agy (per model group). Not for opencode. The **Usage left** meters at the bottom of the sidebar panel (a gauge icon on the collapsed rail) shows each provider's tightest limit among its own models, its first group (agy: Gemini Models, not the Claude and GPT models it also offers); hovering opens every provider's limits, and a click keeps them open until a click elsewhere or Esc.
6. Permission bypass per profile (default on); a tab's permission mode is picked in the chat bar (see 8).

**Views & input**
7. Many tabs, `Ctrl+Tab` / `Ctrl+Shift+Tab`. **Drag a tab** to reorder; the window keeps the order by session id across restarts (`moa.tabOrder`). A tab, like a sidebar row, is highlighted as one shape: its label and × draw no block of their own. The bar's **+** opens either a **new session** (a project, then a provider) or a **Terminal**: a plain shell (provider `shell`, built-in profile `terminal`: PowerShell 7 when installed, else Windows PowerShell, else cmd; Ctrl+C is its Stop) in a project's folder or, without one, the user's home folder (built-in project `_home`). Neither built-in is listed with the projects or the agent profiles. A terminal tab has a console icon, is named by its folder, is the terminal alone, and closing it while it runs asks first (a dev server in it stops).
8. **Chat | Terminal per tab** (toggle top right). New claude tabs open in Chat. New agy and opencode tabs open in Terminal, and their Chat is labelled **beta** (`ProfileCapabilities.transcriptBeta`). Their chat is rebuilt from sources that lag or miss turns (agy: an ACP load; opencode: its TUI API), while claude's reads its own transcript file.
   - **Terminal** is the terminal alone, filling the tab and typed into directly. Menus, approvals and trust dialogs are answered there.
   - **Chat** is the conversation (markdown, code blocks, collapsible tool calls and thinking) plus the **chat bar**. The terminal keeps running behind it.
     - **Turns:** consecutive assistant messages render as one turn. Its tool calls fold into a "Ran N tools" row with a spinner while one runs and "· N failed". Failed tools and the last edit stay visible, and failed tools open by default. A faint footer shows the turn's stats ("2m 14s · 38k tokens · $0.12"). Hovering shows the time and **Copy reply**; tool output has a Copy button.
     - **Diffs** come from the agents' own hunks: claude's `structuredPatch` (MultiEdit's `edits[]` without line numbers), opencode's `metadata.diff`, and for agy a line diff of the whole old and new file it sends (verified end to end: an edit of line 30 starts its hunk at 28). Hunks have line numbers, 2 context lines and +N/−N, capped at 400 lines.
     - **Special tools:** ExitPlanMode's plan renders as markdown, TodoWrite and agy's plan as checklists, and Agent output as markdown. Bash shows its description as the title and the command as the detail. MCP tools read "Server Name · tool". Inputs show as key: value with real newlines.
     - **Images** (screenshots in tool results, images the user sent) are thumbnails, click to enlarge. A block carries only an id and the window fetches the image with `transcript.image`, so snapshots stay small.
     - **Not the user's messages:**
       - claude's compaction summary is a "Conversation compacted" divider with the summary folded;
       - `[Request interrupted…]` is a faint "Interrupted";
       - a `<task-notification>` (a background command or subagent reporting back) is a faint notice with its summary;
       - a message typed while claude works is recorded as `attachment/queued_command` (origin human), which the chat shows as the user's (verified with the CLI);
       - `!cmd` shows as a command with its output.
     - **Rewinds:** after a rewind, only the branch ending at the newest record shows (claude `parentUuid`, `logicalParentUuid` across compaction).
     - **Markdown:** task lists keep ☐/☑. Remote images never load (shown as a link). Links other than http(s)/mailto are plain text, since a relative link opened a dead `wails://` page. Rendered markdown is cached (LRU).
     - **opencode:** errors show as an error notice, and an abort as "Interrupted".
     - The chat bar is a composer: `📎  Model ▾  Effort ▾  Mode ▾  … Send/Stop`. Its placeholder says "/ for commands, @ for files".
     - The send button becomes **Stop** only while the agent is working and nothing is typed; Esc in an empty chat bar also stops while it works. "Working" comes from claude's hooks (`UserPromptSubmit` … `Stop`, or 15 s without output, since an interrupted turn may send no `Stop`); for agy and opencode it is output in the last 1.5 s.
     - Sending types the message (bracketed paste), waits until the TUI's output goes quiet (≥150 ms, ≤2 s), then presses Enter: claude turns an attached image's path into "[Image #1]" and swallowed an Enter sent with the paste. The daemon refuses `input.text` while its own screen shows a menu or dialog, as a second check behind the chat bar's.
     - A sent message shows at once as a faded bubble until the transcript has it. If it still isn't there **45 s** later while the agent is idle, the bubble offers **Retry** (types the same text again; the daemon still checks for a menu) and **Edit** (puts it back in the chat bar).
       - **Matching:** a bubble matches a user message no older than its send (2 s of clock skew; opencode stamps whole seconds), else by count (agy has no times). The count is re-anchored when another conversation replaces the chat (/clear). agy's message ids are scoped to their conversation (`<conv8>-m0`), so a new conversation never looks like the old one.
       - **Sending lives outside the chat bar:** a per-session outbox (`chatbar/outbox.svelte.ts`) keeps the queue, the order and what comes back. A refusal that arrives while the tab shows Terminal or another tab is waiting in the box when Chat shows again.
       - **Connection loss or a client timeout** keeps the bubble with "it may have arrived, check the terminal" instead of handing the text back, which invited a duplicate. Daemon refusals hand it back.
       - **Healing:** a stale bubble makes the chat resubscribe after 12 s, then 30 s, then 60 s, then stop, never while the agent works. Each resubscribe was a full reload (for agy, an `agy acp` process).
     - **Activity line** at the end of the conversation while the agent works: what it is doing (the running tool's title, else "Thinking") and for how long ("Running npm test · 40s"). Not shown before the conversation is ready or during a TUI's start-up burst.
     - **Model chip** shows the model the agent reports, else the one requested at launch, else "Default model". claude reports through its statusline ("Sonnet 5.5"); opencode through its API (the last reply since the tab started, else an earlier reply, else `GET /config`). agy reports nothing, so its chip shows what moa launched it with. The list comes from `models.list`: claude's aliases (fable, opus, sonnet, haiku), `agy models` grouped by base model (`gemini-4-hydrogen-high/-xhigh/…` → "Gemini 4 Hydrogen"), `opencode models` (with a search box).
     - **Effort chip** ("High effort ▾") lists only what the current model takes (`ModelOption.efforts`): claude low…max for every alias (a fixed table for the current generation; Claude Code itself can't list them); agy per base model from its variant ids (Hydrogen low…xhigh, Flash low…high, the Claude/GPT models none), launched as the variant id (`gemini-4-hydrogen-xhigh`), with no "Default" since one level is always chosen; opencode none (its TUI has no `--variant`). Hidden when the model has none. Changing the model moves the effort to the closest level it has. A launch with an effort the model lacks is refused.
     - **Mode chip** ("Ask first ▾"), from `Profile.permissions`: claude `--permission-mode` (Ask first = `manual`, Accept edits, Plan, Don't ask, Auto, Skip permissions); agy `--mode` (Ask first = no flag, Accept edits, Plan, Auto, Skip permissions = `--dangerously-skip-permissions`); opencode `--agent build|plan`, Auto = `--auto`, Skip permissions = the permission-allow config. Auto and Skip permissions run without asking, so they are only offered — and only accepted by the daemon — on a profile with `skipPermissions: true` (user's decision, 2026-11-28). An explicit pick always sends its flag; no pick keeps the profile's default. The last pick is remembered per profile, like model and effort.
       - Each chip drafts a pick; **Apply** restarts the tab in the same place with the flags: a new session while there is no conversation yet, otherwise the same conversation resumed (verified end to end: claude resumed with "Haiku 5.5 with high effort" and "accept edits on", the conversation intact). Not while the agent is working. A tab keeps its other picks (changing the effort keeps its mode).
       - **opencode switches a started conversation's model in place** (`session.switchModel`), since a resumed one ignores `--model`. The daemon opens the TUI's own model dialog through its API (`POST /tui/open-models`, which leaves the prompt's text alone), types the model's display name (from `GET /config/providers`) into its search, moves the highlight with the arrow keys onto the row that is exactly that model and provider, and presses Enter only once the highlighted row reads as it. The search is fuzzy and doesn't rank the exact name first ("GPT-5.4 mini Fast" above "GPT-5.4 Fast"), and the highlighted row is drawn with a background only, so the daemon's screen also reads each row's background (`Session.ScreenBg`). Nothing is typed until the dialog is on screen; anything unexpected closes it with Esc (only while it is up: on the main screen Esc interrupts) and the picker shows why. Success is the footer naming the model ("Build · GPT-5.4 Fast OpenAI"). It runs under the input lock after the usual screen check, never while the agent works. The chip then shows the new model until a reply after the switch reports one. Verified end to end with opencode 1.19.6 (2026-11-29) on four models, two of them not the first match.
       - opencode keeps a resumed conversation's own model: `--session <id> --model X` and `POST /api/session/{id}/model` both left the next reply on the old model (opencode 1.19.6). So for a started opencode conversation the model Apply is off and points to `/models` in the terminal, and moa passes no `--model` when resuming or continuing opencode.
     - **"/" menu** (first character of the message): the agent's slash commands from `commands.list` — claude built-ins + custom commands (`~/.claude/commands`, `<project>/.claude/commands`, named by file; a subfolder shows in the source) + skills + **claude's own list** for the folder (plugins, plugin skills, commands moa doesn't know). That list is the `slash_commands` of the init record from `claude -p --output-format stream-json --verbose --no-session-persistence --strict-mcp-config --settings {"disableAllHooks":true} --model <a name that doesn't exist> .`, run in the project folder and stopped once init is read. It is cached 10 min per folder, and the chat bar asks for it when it appears. The model name is invalid on purpose: a `/cost` prompt is no longer a local command (claude 2.1.332 sent it to the model, $0.11 a run), while an unknown model is rejected locally after init ($0, no API call); agy `agy -p /help` (no quota, cached 10 min) merged with rename/clear/model/usage/help; opencode the tab's `GET /command` + its TUI commands. **"@" menu**: files of the project folder from `files.list` (`git ls-files` with `GIT_OPTIONAL_LOCKS=0`, else a bounded walk skipping build/dependency folders; read-only). ↑/↓, Enter/Tab inserts, Esc closes.
     - **Attachments** (📎 button, paste an image, drop files; their chips sit above the text, with thumbnails): stored by the daemon under `~/.moa/state/attachments/<date>/` (≤ 20 MB, names sanitized, deleted after 14 days), never in the project; the message gets their absolute paths, one per line. The agents may read that folder without asking: claude through a `Read(//c/…/attachments/**)` allow rule in the session's own settings (not `--add-dir`, which makes claude ask to trust the folder in every session — a dialog moa must not answer), agy by the path alone (no `--add-dir`: agy records the alphabetically first workspace as the conversation's folder, so a session in `D:\Code\x` was listed under the attachments folder and vanished from its project), opencode an `external_directory` allow rule merged into `OPENCODE_CONFIG_CONTENT`. Verified with an image saying "ZEBRA 47" in Ask first mode: claude and agy (also without `--add-dir`, in `D:\Code\test-moa`) read it without a prompt; opencode read the file without a prompt but its default model (deepseek-v4.1-flash) can't see images.
       - Model and effort are checked against `^[A-Za-z0-9._:/\[\]-]{0,120}$` before they become arguments.
9. **The agent waiting on the user shows as a card docked right above the chat bar** (chat view only), so it never scrolls out of sight:
   - a question or permission request (claude AskUserQuestion via hooks, opencode via its API): options as buttons; a typed answer goes through the chat bar;
   - a TUI selection menu (agy and claude dialogs, `/model`, permission prompts): its question and options are **read from the screen** and shown as buttons. A click moves the cursor with arrow keys, **re-reads the screen, and presses Enter only if the cursor is on the chosen option**; otherwise nothing is answered and the card says to use the terminal;
   - anything it can't read: "*Agent* is waiting for you" with **Answer in the terminal**.
   The chat bar waits while a menu or terminal-only prompt is open, so Enter can't pick a menu's default. Dismissing a card only hides it: the chat bar keeps waiting while the screen still shows the prompt, and it re-reads the screen right before every send (detection alone lags behind output). A menu pick checks the same title and options are still on screen before each key. The daemon refuses to type a rename into a tab that is busy or shows a dialog.
   - **Nothing is answered on the user's behalf**, folder trust included: it shows as a menu card like any other.
10. Agents without a chat view open on the terminal and hide the toggle.
11. Collapsible sidebar (`Ctrl+Shift+B`, or the toggle on the rail): collapsed, only the icon rail stays; a view icon opens the sidebar on that view.
12. Terminal: colors, resize, clickable links, Windows Terminal–style copy/paste.
13. Closing a running tab asks for confirmation. Exited tabs are marked with **Run again** / **Close**.
14. Dark themes, picked with the palette icon on the sidebar's rail, which opens a dialog with a live miniature of each (a pick applies at once): **Glass** (default: frosted panels over a soft glow), **Frosted** (see-through: the window is always translucent — macOS vibrancy, built with `-tags private_mac_apis`; Windows 11 Acrylic — and only this theme leaves the page clear, so the desktop shows through blurred), **Graphite** (flat), **Floating** (two soft cards), **OLED** (pure black). Semi-monochrome: providers are told apart by their own logos (Claude, Antigravity, OpenCode) in one color, not by color; red stays for warnings. Menus, dialogs, pickers and dropdowns share one surface per theme (`--pop-bg`, `--pop-blur`, `--pop-border`, `--pop-radius`, `--pop-shadow`, and `--scrim` behind dialogs); Frosted makes it like its panels (white glass tint, the same border, rim and radius) rather than a dark box. Dropdowns are moa's own (`core/ui/Select.svelte`), never the system's. Anything still on its way shows `core/ui/Spinner.svelte` (a gradient arc round a faint track, an optional shimmering label), never a bare "Loading…". A theme is CSS tokens (`ui/src/styles/themes/<id>.css`) plus one entry in `ui/src/modules/themes/registry.ts` (which also holds its terminal colors); the pick is kept in `ui.json`. The window is frameless: moa draws its own title bar above both panels (the mark and wordmark, then where you are: the active tab's project › conversation with its agent, model and state; on the right how many sessions run and how many need you (a click shows the first), then minimise / maximise / close; the sidebar toggle sits in the sidebar, next to Add (on the rail when collapsed)); its empty part and the tab bar's move the window, and a double click maximises or restores it. The mark is the pixel head of the owner's manto-nih portfolio in grays (`ui/src/core/ui/MoaMark.svelte`, the same pixels as `build/appicon.png` and `build/windows/icon.ico`, whose small sizes are the bare pixel art at whole-pixel scales).

**Resilience**
15. Sessions keep running when the window closes; tabs and output come back when it reopens.
16. Updating the app (`wails3 task install`) does not kill sessions.
17. **Lost connection to the daemon · Reconnect** banner.

**Under the hood**
18. All moa files in `~/.moa\`; dev and stable are fully separate.
19. The user's environment is re-read from the registry for every new session.

## 3. Architecture

```
┌──────────────── moa.exe (Wails) ────────────────┐          ┌──────────── moa_daemon.exe ────────────┐
│ app/  EnsureDaemon, OpenConfigFolder            │          │ daemon/  HTTP+WS, token, lifecycle     │
│ ui/   Svelte: sidebar, tabs, chat, terminal     │──WS─────▶│ daemon/rpc  module router              │
│       xterm per opened tab                      │ 127.0.0.1│ core/  config · launcher · providers   │
└─────────────────────────────────────────────────┘ + token  │        sessions(pty) · history · usage │
                                                             │        transcript · prompts · acp      │
   claude ──hooks/statusLine──▶ moa_daemon hook|statusline ─▶│                                        │
                                                             └─┬──────────────┬──────────────┬────────┘
                                                               ▼              ▼              ▼
                                                         PTY: claude     PTY: agy      PTY: opencode --port
                                                                        + agy acp       (TUI's own API)
```

Principles:
- **The daemon owns every process and all session state.** The window only displays. The UI talks to the daemon directly.
- **Output always comes from the PTY.** Chat is a structured view of the same session, so switching views never restarts anything.
- **One way in:** chat-bar text, prompt answers and terminal keystrokes all reach the PTY (or the provider API for opencode prompts) through the daemon.
- **Modular per domain:** one folder in `core/` + `proto/<domain>.go` + `ui/src/modules/<domain>/`.

## 4. Folder structure

```
moa/
├── AGENTS.md  CLAUDE.md  IDEAS.md  Taskfile.yml  go.mod
├── docs/PLAN.md
├── cmd/moa/                 Wails app
├── cmd/moa_daemon/          main.go (serve | hook | statusline), modules.go (← active modules)
├── core/
│   ├── home/  logging/  config/  launcher/  acp/  pty/ (ConPTY + Job Object)
│   ├── providers/           api.go, screen.go, text.go, models.go, registry/, claude/, agy/, opencode/
│   ├── sessions/            manager, session, remove, tail, ring buffer, keys
│   ├── history/  models/  usage/  transcript/  prompts/  commands/  files/  attachments/  discord/
├── daemon/                  server, auth, discovery, instance lock, Job Object, rpc/
├── client/                  discover/ping/ingest
├── app/                     Wails service: EnsureDaemon, AddProject, OpenConfigFolder, Info
├── proto/                   contract: version, config, session, input, history, models, commands, attachments, usage, transcript, prompts, discord
├── version/  scripts/install.ps1  build/ (icon, manifest, wails dev config)
└── ui/src/
    ├── core/                rpc.ts, stream.ts, wails.ts, types.ts, modules.ts, ui/ (Icon, Dialog, ProviderChip)
    └── modules/             connection, layout, profiles, projects, history, usage, models, permissions, commands, attachments, tabs,
                             terminal, chat, chatbar, prompts, discord
```

## 5. moa data: `~/.moa\`

```
.moa\
├── bin\            moa.exe, moa_daemon.exe
├── config\         (can be a private git repo)
│   ├── config.json
│   ├── claude\     settings.json, mcp.json, append-prompt.md   (optional)
│   ├── agy\        settings.json                               (optional)
│   └── opencode\   opencode.json                               (optional; default: the user's own config)
├── device.json     { "codeRoot": "D:\\Code", "binaries": { "claude": "", "agy": "", "opencode": "" } }
├── state\          daemon.json, daemon.log, ui.json, usage.json, discord.json, sessions\<id>\, webview\,
│                   footprint.json (what moa placed outside .moa, see docs/agents.md), agy-plugin\
└── dev\            same layout, used by `wails3 task dev`
```

`config.json` (created on first run with no projects):
```json
{
  "projects": [{ "id": "okanote", "name": "OkaNote", "path": "okanote" }],
  "profiles": [
    { "id": "claude",   "name": "Claude",      "provider": "claude" },
    { "id": "agy",      "name": "Antigravity", "provider": "agy" },
    { "id": "opencode", "name": "OpenCode",    "provider": "opencode" }
  ],
  "ui": { "defaultView": "chat" },
  "terminal": { "fontFamily": "Cascadia Mono", "fontSize": 14, "scrollback": 10000 },
  "ringBufferBytes": 2097152
}
```
- `path` is relative to `codeRoot` or absolute. Profiles may add `args[]`, `env{}` (values may use `${env:NAME}`) and `skipPermissions`.
- The config is re-read on every request (no watcher). Parse errors show in the sidebar with a line number.

## 6. Providers

| | **claude** | **agy** | **opencode** |
|---|---|---|---|
| New / Continue / Resume | `--session-id <uuid>` / `--continue` / `--resume <id>` | — / `--continue` / `--resume <id>` | `--port N` / `--continue` / `--session <id>` |
| Skip permissions | `--dangerously-skip-permissions` | `--dangerously-skip-permissions` | `OPENCODE_CONFIG_CONTENT={"permission":"allow"}` (merged with the user's config) |
| Central settings | `--settings state/sessions/<id>/claude-settings.json` = user's `config/claude/settings.json` + moa hooks + statusLine; `--mcp-config`, `--append-system-prompt-file` when present | `--settings config/agy/settings.json` when present | `OPENCODE_CONFIG` when `config/opencode/opencode.json` exists |
| Agent session id | known up front; `SessionStart` hook gives `transcript_path` | one-shot ACP `session/list`, newest in the folder not bound to another tab and not existing at launch | TUI API `GET /session`, newest created in the folder, not bound elsewhere, no child sessions |
| History | `~/.claude/projects/<encoded path>/*.jsonl`; title = custom title → AI title → first user message | ACP `session/list` (filtered by `cwd` in moa) | `opencode session list --format json` (filtered by folder) |
| Chat transcript | incremental tail of the jsonl | **one-shot `agy acp` process per load** (`session/load`), at most every 3 s, after output settles | TUI API `GET /session/{id}/message` |
| Usage | statusLine `rate_limits.five_hour/seven_day` | `agy -p /usage` every 5 min while a window is open | — |
| Structured prompts | `PreToolUse`/`PostToolUse`/`PostToolUseFailure` hooks on `AskUserQuestion` (single question); answer = digit, custom text = "Type something" digit, pause, text (control characters removed), pause, Enter | — (menu card read from the screen) | `/api/session/{id}/permission` and `/question` + reply endpoints |

Launcher: `device.json` override → `LookPath` with the user's fresh environment (`Token.Environ(false)`, so nothing leaks from the daemon's parent) → npm `.cmd` shims are followed to their real `.exe` (or `node <script>`).

## 6b. Browser pane

A session's pages, next to its chat or terminal (**Browser** in the tab bar, or Ctrl/⌘+Shift+P). The pane can be resized, and its width is remembered.

**The native view** (`app/webpane`): a second native web view placed inside moa's window, one per session. It lives as long as the session, so switching tabs keeps the page and its state.
- **Windows:** a WebView2 controller, a child of moa's HWND, made with `go-webview2` (Wails' own binding is internal). It uses its own environment and profile in `~/.moa/browser`, so pages get no Wails bridge and no daemon token. go-webview2 wraps neither `CallDevToolsProtocolMethod` nor the controller's `Close`, so they are called through the WebView2 COM vtable (slots documented in `view_windows.go`). A screenshot is `Page.captureScreenshot`. A hidden WebView2 stops drawing and its capture never finishes, so a capture of an unshown page (an agent's) briefly shows it outside the window's client area.
- **macOS:** a WKWebView added over Wails' view (cgo, `view_darwin.m`). Untested so far: written on Windows, it still needs a first build and run on a Mac. WebKit has no public way to pick its data folder: on macOS 14+ the pane has its own data store (`dataStoreForIdentifier:`), which lives under `~/Library/WebKit`; older macOS shares the app's store.
- **Placement:** the UI leaves an empty spot and sends its rectangle (CSS pixels plus devicePixelRatio) on every layout change, and the view is placed there. A native view draws over the whole page, so while one of moa's menus, dialogs or popovers reaches into the pane, the view is taken off screen (`overlays.ts`).

**Ports:** `ports.list` lists the TCP ports the session's processes listen on, except the agent's own. The session's root process is the agent (or a terminal tab's shell): its sockets are left out, and so are those of its helpers carrying its executable's name (agy's server, opencode's API). The pane had opened those as if they were dev servers. Under a shell or runtime root (powershell, cmd, node, python…) only the root's own sockets go, since a node dev server may run under node.
- Windows: the session's Job Object members, then `GetExtendedTcpTable`.
- macOS: the process tree, then `lsof`.

The pane loads the first port by itself (or the one remembered with "Always" for the project) and polls every 2 s while it shows.

**Toolbar:**
- back, forward, reload;
- an address bar: a path of the page's site, `localhost:3000`, a host, a URL, or words to search;
- the dev server port;
- width (Fit, Laptop 1280, Tablet 768, Phone 390, centered);
- **pick an element** (a pointer icon): `page.js` outlines it, then the chat bar gets one pill reading like its opening tag (`<div class="empty">`, as Claude Code shows it). Its details (selector, text, attributes, HTML, the siblings around it marked `<!-- SELECTED -->`, main computed styles, as a `.md`) and a cropped picture are sent as attachment files the agent reads, not pasted into the message. A click on the pill shows them ("Included with your message": the picture, tag and text, "Show N more details" for the rest);
- a **screenshot** into the chat bar, as an image tile (images sit in a row of their own above the pills; a click zooms in);
- **fullscreen**: the pane covers the chat and terminal below the tab bar, the sidebar and tabs stay. It covers rather than replaces them, with a spacer keeping its place, so the agent's terminal is never resized by it. A picked element (once picked, not when picking starts) and a screenshot leave it, since they land in the chat bar;
- **console** warnings and errors, with "Errors to the chat bar";
- DevTools; open in the system browser.

**Page script:** `page.js` is injected at document start in every page. It reports the address and title, captures console errors, and answers snapshot, click, fill and pick, all by `postMessage` (chrome.webview on Windows, a "moa" message handler on macOS).

**Agents drive it:** `moa_daemon browser [--session ID] open URL | snapshot | click REF | fill REF TEXT | screenshot [FILE] | back | forward | reload`.
- The session defaults to `$MOA_SESSION_ID`, set in every tab.
- The command calls `browser.act`. The daemon broadcasts `browser.request`, and the window acts and answers with `browser.reply` (30 s timeout, an error at once when no window is connected).
- `snapshot` numbers the page's controls for `click` and `fill`.
- An agent's path goes to the session's dev server.
- The page never opens or moves for an agent: a dot on the Browser button tells the user.
- Under Git Bash (claude's Bash tool on Windows), MSYS rewrites a `/path` argument to `C:/Program Files/Git/path`; the command turns it back with `cygpath -u`.
- The agent is told the command exists by the agent kit (6c); without that it never looks for it.

## 6c. Agent kit

An agent only uses what it was told about: `moa_daemon browser …` existed for a while before any agent knew of it. `core/agentkit` is the one catalogue of what moa itself lets a session's agent do, and the one place that tells it.

- A domain describes itself once: `browser.Tool()` returns `agentkit.Tool{Name, Summary, Usage, NeedsWindow}`. `Tool.Help()` is what both `moa_daemon browser --help` and the agent read, so the two can never drift apart.
- The catalogue is assembled in `cmd/moa_daemon/modules.go` (`agentKit()`: `agentkit.New(browser.Tool()).WithNotes(attachments.Note())`), so agentkit imports no domain and a deleted folder takes its line with it. Notes (`agentkit.Note`) are what is not a command: how attachments and picked elements reach the agent.
- `moa_daemon guide` prints the kit exactly as agents read it. [docs/agents.md](agents.md) is the full account: what each agent is told and how, and what moa places outside `~/.moa`.
- `Kit.Instructions(daemonExe)` renders it as markdown: what moa is, that `$MOA_SESSION_ID` is already set, the full path of `moa_daemon`, then one section per tool. It is rendered once at daemon start and handed to the session manager (`WithInstructions`), which passes it to every launch as `providers.LaunchRequest.Instructions`.
- Each provider delivers it however its CLI can, writing `~/.moa/state/sessions/<id>/moa-instructions.md` (`providers.WriteInstructions`):
  - **claude:** merged with the user's `~/.moa/config/claude/append-prompt.md` into that one file, passed as `--append-system-prompt-file`. moa's text first, the user's after it; a second flag is undocumented, so there is one file.
  - **opencode:** the file's path is appended to `instructions` in `OPENCODE_CONFIG_CONTENT`, keeping the user's own entries and their order. opencode has no `--append-system-prompt`.
  - **agy:** has no flag for an extra system prompt, so moa installs an agy **plugin** whose rule, active only when `MOA_SESSION_ID` is set, tells it to run `moa_daemon guide` (verified 2026-11-30; `core/providers/agy/plugin.go`, docs/agents.md). It lives outside `~/.moa`, so it is recorded in the footprint manifest and `moa_daemon uninstall` removes it.
  - **shell:** a terminal tab with no agent; nothing to tell.
- `~/.moa/bin` goes first on every session's PATH when it exists, so `moa_daemon` runs by name. The instructions carry the absolute path too, for a profile that rebuilds PATH or a build that was never installed.

## 6d. Discord presence

While sessions run, moa can show them on the user's Discord profile ("Playing moa"). Off until turned on in Settings → Discord presence; the choice is per machine (`state/discord.json`).

- **Transport:** the Discord desktop app's local RPC, never Discord's servers: `discord-ipc-0…9` as a Unix socket (`$XDG_RUNTIME_DIR`, `$TMPDIR`, `/tmp`, and the Flatpak/Snap folders inside them) or a Windows named pipe, opened for overlapped I/O so the reply reader never blocks a write. Frames are an 8-byte header (opcode, length; little-endian) and JSON: a handshake with moa's application id (`discord.ClientID`, not a secret), then `SET_ACTIVITY` with the daemon's pid, so Discord drops the presence by itself when the daemon exits.
- **What it shows:** the tab the window shows (`discord.focus`), else the session that printed last. *Details:* "Working on <project>", the conversation's title, or "Using moa", as the user chose; a project on the hidden list is never named. *State:* the busiest tab's state (waiting for you > working > idle; terminals have none) and the number of sessions. The timer starts at the oldest running session. The large image is `moa`; the small one is the provider's (`claude`, `opencode`, `agy`, `terminal`) with the model as its tooltip. Up to two link buttons. Nothing running: the presence is cleared.
- **Pace:** checked every 2 s; a change goes out at most every 15 s (Discord takes 5 updates per 20 s). A tab's state counts only once it has lasted 5 s, so a working/idle flicker never reaches Discord. Discord closed: retried every 30 s, silently; the dialog says so.
- **State:** waiting = an open prompt or a hook's "needs input" (`prompts.Module.Waiting`), working = the rename's busy signal; both are injected in `modules.go`, so `core/discord` imports neither.
- A dev daemon never connects: two daemons would fight over one presence.
- The dialog's preview is the daemon's own `Build` output, so it is exactly what friends see.

## 7. Sessions & daemon
- Each session runs in ConPTY inside a Job Object (kill-on-close); the daemon itself sits in a kill-on-close job, so agents never outlive it. Helper processes (`agy acp`, `agy models`, `agy -p /usage`, `opencode models`, a temporary `opencode serve`) run in their own kill-on-close jobs with a `WaitDelay`.
- Closing a tab waits for its agent to exit before its state is deleted; a history delete stops if the open tab's agent didn't exit.
- Output is read continuously into a 2 MB ring buffer and fanned out to subscribers; slow subscribers are dropped (they reconnect and replay).
- On attach the buffer is replayed, and the first resize nudges the size so full-screen TUIs repaint.
- `state/daemon.json` holds `{pid, port, token, protocolVersion, startedAt}` (written atomically). A second daemon for the same `MOA_HOME` exits immediately: a named mutex per home, plus a ping of the running one. Leftover `state/sessions/*` are cleaned at start.
- `resumeId` must match `^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`; model and effort `^[A-Za-z0-9][A-Za-z0-9._:/\[\]-]{0,119}$`.
- A tab binds to its agent conversation, and never to one another tab already has (agy: conversations that existed at launch are skipped too; opencode: newest created, child sessions skipped). A bound agy/opencode tab follows `/clear` or `/new` typed in its TUI: after new output, at most every 15 s, it moves to a newer conversation in the folder that this tab started (agy: not on disk at launch; opencode: created after the bound one), that no other tab has. Before this, the chat, rename and delete stayed on the old conversation.
- Idle shutdown: no sessions and no window for 60 s.
- The app starts the daemon detached (breakaway from the launcher's job when allowed) and waits for `daemon.json`.

## 8. Protocol v1 (additive only)

Control: `GET /ws/control?token=` — JSON `{id?, type, data}`; replies echo `id`, events have none.

| Message | Request | Reply / event |
|---|---|---|
| `hello` | `{protocolVersion, client}` | `{protocolVersion, daemonVersion, dev}` |
| `daemon.shutdown` | `{}` | `{}` — ends every session, then the daemon exits (the title bar's daemon chip) |
| `config.get` | – | `{projects, profiles (+ `permissions[]`), ui, terminal, errors, paths}` |
| `config.removeProject` | `{projectId}` | takes a project out of config.json (not `_scratch`/`_home`); the folder is never touched |
| `ui.get` / `ui.set` | – / `{sidebarCollapsed, lastProfileId, theme}` | |
| `session.list` / `create` / `kill` / `remove` | `{projectId, profileId, mode, resumeId?, model?, effort?, permission?}` / `{id}` | `Session` (+ `model?, effort?, modelName?, permission?`), `{session, alreadyOpen}` |
| `input.text` / `input.keys` / `input.stop` | `{sessionId, text}` / `{sessionId, keys[]}` / `{id}` | |
| `session.screen` | `{id, lines?}` (default 40, max 200) | `{lines[], ok}`: the last non-blank lines as drawn now |
| `history.list` | `{projectId, profileId, limit?, query?}` | `[{id, title, updatedAt}]` |
| `history.rename` / `history.delete` | `{projectId, profileId, id, title}` / `{projectId, profileId, id}` | |
| `models.list` | `{profileId}` | `{profileId, models[{id, name, efforts?}], efforts[], resumeKeepsModel?, switchesInPlace?, perModelEfforts?}` |
| `session.switchModel` | `{id, model}` | `{}` once the agent's own picker shows the model (opencode) |
| `commands.list` / `files.list` | `{sessionId}` / `{sessionId, query?, limit?}` | `[{name, description?, source?}]` / `[{path, dir?}]` |
| `attachments.put` | `{sessionId, name, data (base64)}` | `{path}` |
| `usage.get` / `usage.refresh` | – / `{profileId}` | `[{profileId, windows[], updatedAt, error?}]` |
| `transcript.subscribe` / `unsubscribe` | `{sessionId}` | first event is a full reset |
| `transcript.image` | `{sessionId, imageId}` | `{mime, data (base64)}`: an image a chat block names (`Block.image`, `ToolBlock.images`) |
| `ports.list` | `{sessionId}` | `[{port, pid, process?, address?}]` the session's processes listen on |
| `browser.act` | `{sessionId, action, args?}` (from `moa_daemon browser`) | `{text?, data?, mime?}` once the window answered |
| `browser.request` (event) / `browser.reply` | `{id, sessionId, action, args?}` / `{id, text?, data?, mime?, error?}` | the window acts on its Browser pane for an agent |
| `prompts.get` / `prompts.answer` / `prompts.dismiss` | `{id}` / `{sessionId, promptId, optionId?, text?}` / `{id}` | |
| `discord.get` / `discord.set` | – / `{enabled, show, hideModel?, hideState?, hiddenProjects[], buttons[{label, url}]}` | `{settings, status{state, user?, error?}, preview?}` |
| `discord.focus` | `{sessionId}` (the tab on screen, "" for none) | – |
| events | | `session.created/updated/removed`, `usage.updated`, `transcript.update`, `prompts.update`, `discord.updated` |

PTY stream: `GET /ws/session/{id}?token=` — binary frames both ways (replay first), plus a JSON text frame `{"type":"resize","cols","rows"}`.
Ingest: `POST /ingest?kind=hook|statusline&session=<moa id>` with header `X-Moa-Token`; the body is the agent's original JSON.

## 9. UI notes
- An xterm instance is created when a tab is first shown (the daemon replays the screen) and disposed when the tab closes. WebGL only for the visible terminal.
- Agent output in the chat is sanitized with DOMPurify, with forms, inputs, buttons and `style` forbidden; a code block's Copy control is a `span`.
- Menu detection reads only the **bottom 6 lines** of the screen after output goes quiet, looking for explicit markers (`↑/↓`, any "Enter to <verb>" — claude's `/model` says "Enter to save" —, "Return to" only with a TUI's verbs (confirm, select, continue, save…; "return to the previous step" is prose), agy's "enter Confirm", claude's panel footers ("Esc to close", "Esc to go back", "←/→ to switch", "↓ to navigate" — /usage, /status, /help, /config, /permissions, /mcp, /resume), `(y/n)`, "trust this folder", "Do you trust / want to proceed / want to make this edit", `❯ 1.`). "Esc to cancel" alone is not a marker: it is agy's footer while it works. The agent's own answer text sits above the bottom lines, so it cannot trigger the "waiting for you" card.
- **The daemon keeps its own screen per session**: a headless VT emulator (`charmbracelet/x/vt`) fed the same output as the ring buffer, sized with the tab. `session.screen` returns its last non-blank lines. The daemon's dialog checks (typing a message, a rename) read this drawn screen rather than raw output, which still holds dialogs already answered and footers already redrawn. The emulator's replies to terminal queries are drained and dropped: the TUI gets its answers from the window's xterm.
- **claude: the input box must be on screen.** `input.text` (and a rename typed into the tab) is refused unless the bottom lines show claude's input box: a `❯` line under a full-width `─` rule, closed by another rule. claude keeps the box while it works, and its panels and menus replace it. Footer markers alone missed the user's `/usage`: the message went into the panel, never reached claude, and stayed pending (2026-11-28). A panel taller than the terminal has its footer pushed off the screen, but the box is still missing. Providers opt in with `providers.InputBoxReader`. For claude the box alone decides, in the daemon and in the chat bar's detection. Markers would read the agent's own text above the box ("press Enter to …") as a menu.
- **The screen is checked twice, under the input lock:** once when the message's turn to type comes, and again right before Enter. A permission dialog that opened while the paste settled would otherwise take that Enter as "Yes". If one appeared, Enter is not pressed and the message is reported as not sent. Once the caller has given up (10 s), a write that unblocks later never presses Enter. When the daemon's screen can't be read, the raw output is checked instead of nothing.
- A structured answer is typed under the same lock, and only while the question still has the screen (claude's input box is not shown). A stale question would otherwise send "N" + the text as a message.
- **"Waiting for you" ends when the input box returns:** claude sends no hook when a permission is answered in the terminal, so the chat bar stayed blocked for the rest of the turn.
- **A claude turn stopped with Esc ends when its screen shows the input box without "esc to interrupt"** (`providers.ScreenTurnReader`). No Stop hook comes in that case.
- A refused message goes back into the chat bar with the reason and a **Press Esc** button. The "waiting" card has **Close with Esc**, and a menu card has **Esc**. The key is sent only when the user clicks.
- Shortcuts: `Ctrl+Tab`, `Ctrl+Shift+Tab`, `Ctrl+Shift+B` (sidebar), `Ctrl+Shift+M` (Chat/Terminal), Enter / Shift+Enter in the chat bar, Esc on an empty chat bar = Stop. `Ctrl+W`, `Ctrl+F`, `Ctrl+B` are left to the TUIs.

## 10. Build & dev
| Task | |
|---|---|
| `wails3 task dev` | dev daemon + `wails3 dev` with `MOA_HOME=~/.moa/dev` |
| `wails3 task build` | `build/bin/moa.exe` + `moa_daemon.exe` |
| `wails3 task test` | `go vet` + `go test ./...` + `svelte-check` |
| `wails3 task install` | copy to `~/.moa/bin`, Start Menu shortcut; a locked `moa_daemon.exe` is skipped (the old daemon keeps serving) |

## 11. Findings that shaped the design (spikes, 2026-11-28)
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

## 12. Verification done
- Go unit tests (config, launcher, providers' parsers, sessions incl. real ConPTY echo, daemon auth/ingest) and `svelte-check`.
- End-to-end through the daemon with the real claude, agy and opencode: create, stream, chat, transcript, history, resume, usage.
- UI in a browser against a `--dev` daemon: chat view, Chat/Terminal toggle, structured prompt + custom answer, key strip, no false menu detection on agent text, collapsible sidebar, close with confirmation, resume from history.
- Native app: starts the daemon (~0.7 s), keeps WebView2 data in `~/.moa`, sessions survive closing the window, idle shutdown without orphan agents, dev and stable separated.
- Memory: `moa.exe` + WebView2 ≈ **230 MB private** with 3 sessions (target ~200 MB not met; WebView2's baseline dominates), daemon ≈ 58 MB, the agents themselves ≈ 1.3 GB.
