# AGENTS.md — development rules for moa

`moa` is a lightweight personal desktop app that runs several CLI agent sessions (claude, agy, opencode) in tabs, plus plain shell tabs. Each tab shows a **Chat** view or a **Terminal** view, with one shared chat bar, and can open a **Browser** pane beside it. Sessions are owned by a Go daemon (`moa_daemon`); the window is Wails (`moa`).
The design is in [docs/](docs/README.md): one file per topic in `system/`, `features/` and `dev/`, indexed in `docs/README.md`, with [docs/overview.md](docs/overview.md) as the summary and locked decisions. Read the topic your change touches, and update it (or add a file and a row to the index) in the same change. Ideas that are not being built yet go in [IDEAS.md](IDEAS.md) — write them down, don't build them.

**Language:** everything in the repo is English — UI text, error messages, comments, docs.

## Stack (locked)
- Go 1.26 (see `go.mod`), **Wails v3.1.x**. Targets: **Windows 11 x64** (WebView2) and **macOS 11+** (WKWebView). Linux is not a target, but don't break its build.
- The CLI is `wails3` on Windows; Homebrew installs the same v3 binary as `wails`, so on macOS every command below is `wails task …`.
- UI: **Svelte 5 (runes) + TypeScript + Vite**, no SvelteKit. Terminal: xterm.js (`@xterm/*`). Chat: `marked` + `dompurify` + `highlight.js`. File view: **CodeMirror 6** (`@codemirror/*`), its languages imported one chunk at a time and its colours bound to moa's `--hl-*` tokens. Icons: `@lucide/svelte` (one import per icon, mapped by name in `ui/src/core/ui/Icon.svelte`; provider logos are moa's own).
- PTY: `github.com/aymanbagabas/go-pty` (ConPTY on Windows, a Unix PTY on macOS). WebSocket: `github.com/coder/websocket`.
- Browser pane (a second native web view in moa's window, `app/webpane`): `github.com/wailsapp/go-webview2` on Windows (Wails' own binding is internal); WebKit through cgo on macOS.
- Daemon screen: `github.com/charmbracelet/x/vt` (a headless terminal, for dialog and input-box checks).

## Commands
| Command | What it does |
|---|---|
| `wails3 task dev` | dev mode (UI hot reload). Data in `~/.moa/dev`, separate daemon from stable |
| `wails3 task build` | Windows: `build/bin/moa.exe` + `moa_daemon.exe`. macOS: the same two binaries plus `build/bin/moa.app` around them |
| `wails3 task test` | `go vet` + `go test ./...` + `svelte-check` + the UI unit tests in `ui/tests/` — **run after every change** |
| `wails3 task test:windows` | cross type-checks the Windows-only code and its tests from a Mac — **run it too when you touch anything platform-specific** |
| `wails3 task install` | Windows: `~/.moa/bin` + Start Menu shortcut. macOS: `~/Applications/moa.app` + `~/.moa/bin/moa_daemon` |
| `moa_daemon uninstall [--yes]` | removes moa: what it placed outside `~/.moa`, the shortcut or app, then `~/.moa` (only lists it, without `--yes`) |
| `moa_daemon guide` | prints what agents in moa's tabs are told (the agent kit, [docs/system/agents.md](docs/system/agents.md)) |

**Testing the UI in a browser:** start a dev daemon (`MOA_HOME=<test folder>`, `build/bin/moa_daemon serve --dev`) and `npm --prefix ui run dev`, then open `http://localhost:9245/?daemon=ws://127.0.0.1:<port>&token=<token>` (port and token are in `<MOA_HOME>/state/daemon.json`). Use a test folder whose profiles have `skipPermissions: false`, and **never** answer an agent's safety dialog (bypass warning, folder trust) on the user's behalf.

## Layout
```
cmd/moa            Wails app (thin)            cmd/moa_daemon   daemon + hook/statusline/browser subcommands
core/<domain>      logic, one folder per domain (config, launcher, providers, sessions, history,
                   usage, models, commands, files, attachments, transcript, prompts, ports,
                   browser, canvas, discord, agentkit, footprint, acp, pty, home, logging)
daemon/ (+rpc/)    transport: HTTP/WS, token, lifecycle, module router
client/            daemon client      app/   Wails service + webpane      proto/   daemon ↔ UI contract
ui/src/core        rpc, stream, base components      ui/src/modules/<domain>   UI per domain
ui/tests           UI unit tests (node test runner)   scripts/   install + macOS bundling
```

## Modularity rules
1. **One domain = one folder** in `core/`, plus `proto/<domain>.go` and `ui/src/modules/<domain>/` when it has UI. A UI-only concern (chatbar, layout, window, themes…) is a `ui/src/modules/` folder with no `core/` twin.
2. A domain the UI talks to implements `rpc.Module` (`Name()`, `Register(*rpc.Router)`), and its message names are prefixed with the domain (`session.create`, `history.list`). A domain nothing calls over the wire (`agentkit`, `launcher`, `home`, `logging`) is a plain package, used from the inside and absent from the module list.
3. Dependencies point one way: `transcript/prompts/history/usage/models/commands/files/attachments/ports/browser/canvas/discord/sessions → providers → acp/pty/launcher/config → agentkit/footprint/home/logging`. `daemon/` and `proto/` **must not** import `core/`.
4. **Add a feature** = new folder + 1 line in `cmd/moa_daemon/modules.go` (+ `ui/src/core/modules.ts`). **Remove a feature** = delete the folder and that line.
5. **Add a provider** = `core/providers/<name>/` + 1 line in `core/providers/registry/registry.go`. Capabilities (history, usage, transcript, prompts, models, permissions, commands) are optional interfaces; `shell` implements none of them and is a plain terminal tab.
6. **Add something agents can use** = the domain exposes `Tool() agentkit.Tool` (a `moa_daemon <name>` command; its case goes in `cmd/moa_daemon/main.go`) or `Note() agentkit.Note` (something that isn't a command, like how attachments arrive), + 1 entry in `agentKit()` in `cmd/moa_daemon/modules.go`. An agent only knows about what moa tells it, and `core/agentkit` is the one place that tells it: claude and opencode get it in their system prompt at launch, agy through its plugin's rule pointing at `moa_daemon guide`, all the same text. Write the help once, as `Tool.Usage` — `moa_daemon <name> --help` and the agent read the same text. Check it with `moa_daemon guide`, and add a line to [docs/system/agents.md](docs/system/agents.md). Never write it into a user's `AGENTS.md`/`CLAUDE.md` or a provider by hand: tabs already open keep their text until the daemon restarts.

## Code rules
- OS-specific code goes in `*_windows.go` / `*_unix.go`, and its tests likewise (`*_windows_test.go` / `*_unix_test.go`) — never assert Windows paths in a shared test. A `runtime.GOOS` check inside a `_unix.go` file is fine for a one-line difference (macOS vs other Unix). Files ≤ ~400 lines. No vague names (`utils`, `helpers`, `common`).
- Comments explain **why**, not what.
- **Svelte 5 runes only:** `$state`, `$derived`, `$effect`, `$props`, `onclick`; shared state in `.svelte.ts` files. **Forbidden:** `export let`, `$:`, `on:click`, `createEventDispatcher`, `writable` stores for new state. Non-UI logic lives in plain `.ts` files.
- Parsers for internal formats (claude jsonl, agy output, opencode API) **must ignore unknown types/fields**, never crash on them.
- A provider that merges moa's own settings into the user's (claude's `settings.json`, opencode's `OPENCODE_CONFIG_CONTENT`) **merges, never replaces**: the user's keys and their order survive.
- Views: **Terminal** is the terminal alone (typed into directly); **Chat** is the conversation plus the chat bar, its only text input. A provider whose chat is rebuilt from a lagging source implements `providers.BetaTranscript`: its tabs open in Terminal and its Chat is labelled beta. What the agent waits on shows as a card docked above the chat bar, never as an extra input. moa never answers a prompt (folder trust included) on the user's behalf.

## Never
- **moa's own data never goes into a project folder.** It lives under `~/.moa` (or `MOA_HOME`): a session's generated settings and instructions go in `~/.moa/state/sessions/<id>/`, never into an `AGENTS.md` or `CLAUDE.md` of the user's. What must live elsewhere (agy's plugin) is recorded in the footprint manifest (`core/footprint`) the moment it is placed, and removed by `moa_daemon uninstall`; [docs/system/agents.md](docs/system/agents.md) lists every such place. Nothing new of moa's own goes outside `~/.moa` without all three.
- moa **never writes the user's own files unasked**, or outside the project folder of the session doing it. Writing them at all is allowed, and is a different thing from the rule above: a rename in a folder panel, a file dropped in. It is doing it on moa's own initiative, or in some other folder, that is not. What an agent in a tab writes through its own tools was never this rule's business.
- The daemon ↔ UI protocol is **additive only**: never change or remove an existing message or field.
- No API keys in moa's config files. Use `${env:NAME}`.
- Dangerous UI actions (closing a running tab, killing) require confirmation.
- Permission bypass only through the per-profile `skipPermissions` option, never hard-coded.
- Never send ACP `session/close` to agy: it cancels the turn the TUI is running.
