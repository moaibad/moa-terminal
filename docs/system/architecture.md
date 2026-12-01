# Architecture

The window, the daemon and the agents, how they talk, the source layout, and what the daemon guarantees.

## Overview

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

## What it guarantees

**Resilience**
15. Sessions keep running when the window closes; tabs and output come back when it reopens.
16. Updating the app (`wails3 task install`) does not kill sessions.
17. **Connection Lost · Reconnect** (and **Daemon Stopped · Start**) action pill in the title bar.

**Under the hood**
18. All moa files in `~/.moa\`; dev and stable are fully separate.
19. The user's environment is re-read from the registry for every new session.

## Sessions and the daemon

- Each session runs in ConPTY inside a Job Object (kill-on-close); the daemon itself sits in a kill-on-close job, so agents never outlive it. Helper processes (`agy acp`, `agy models`, `agy -p /usage`, `opencode models`, a temporary `opencode serve`) run in their own kill-on-close jobs with a `WaitDelay`.
- Closing a tab waits for its agent to exit before its state is deleted; a history delete stops if the open tab's agent didn't exit.
- Output is read continuously into a 2 MB ring buffer and fanned out to subscribers; slow subscribers are dropped (they reconnect and replay).
- On attach the buffer is replayed, and the first resize nudges the size so full-screen TUIs repaint.
- `state/daemon.json` holds `{pid, port, token, protocolVersion, startedAt}` (written atomically). A second daemon for the same `MOA_HOME` exits immediately: a named mutex per home, plus a ping of the running one. Leftover `state/sessions/*` are cleaned at start.
- `resumeId` must match `^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`; model and effort `^[A-Za-z0-9][A-Za-z0-9._:/\[\]-]{0,119}$`.
- A tab binds to its agent conversation, and never to one another tab already has (agy: conversations that existed at launch are skipped too; opencode: newest created, child sessions skipped). A bound agy/opencode tab follows `/clear` or `/new` typed in its TUI: after new output, at most every 15 s, it moves to a newer conversation in the folder that this tab started (agy: not on disk at launch; opencode: created after the bound one), that no other tab has. Before this, the chat, rename and delete stayed on the old conversation.
- Idle shutdown: no sessions and no window for 60 s.
- The app starts the daemon detached (breakaway from the launcher's job when allowed) and waits for `daemon.json`.

## Source layout

```
moa/
├── AGENTS.md  CLAUDE.md  IDEAS.md  Taskfile.yml  go.mod
├── docs/                  README.md (index), overview.md, system/ features/ dev/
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
