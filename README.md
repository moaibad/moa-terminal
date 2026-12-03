<p align="center">
  <img src="build/appicon.png" width="88" height="88" alt="">
</p>

<h1 align="center">moa</h1>

<p align="center">
  One light window for the coding agents you already pay for.<br>
  <strong>claude, Antigravity and opencode in tabs, with a terminal, a file tree, git and a browser beside them.</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/macOS%2011%2B%20%7C%20Windows%2011-4493F8?style=flat" alt="Runs on macOS 11+ and Windows 11" height="20">
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go&logoColor=white" alt="Go 1.26" height="20">
  <img src="https://img.shields.io/badge/Wails-v3-DF0000?style=flat" alt="Wails v3" height="20">
  <img src="https://img.shields.io/badge/Svelte-5-FF3E00?style=flat&logo=svelte&logoColor=white" alt="Svelte 5" height="20">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-4493F8?style=flat" alt="MIT licence" height="20"></a>
</p>

<p align="center">
  <a href="#what-it-does">Features</a> ·
  <a href="#install">Install</a> ·
  <a href="docs/README.md">Documentation</a> ·
  <a href="AGENTS.md">Development rules</a> ·
  <a href="IDEAS.md">Ideas</a>
</p>

<p align="center">
  <img src="docs/assets/readme/ask.svg" width="820" alt="A task typed into moa's chat bar, then the agent reading the file, editing it, showing the diff and running the tests">
</p>

<sub>The clips here are drawings of moa, not recordings: the projects, conversations and results in them are made up, and the shape of the window is the real one.</sub>

## Why I built it

I work with more than one agent in a day. Claude for one thing, Antigravity for another, opencode for a third, and a shell open beside all of them. Each one wants its own terminal window, its own folder, its own place to look things up — and after an hour I had a dozen windows and no idea which one was busy.

moa is the one window I wanted instead:

- **Every provider in one place.** One tab per session, whichever agent it is, in whichever project folder. The window remembers which are running.
- **Light.** The window is a native web view, not a browser bundled as an app, and the agents are the CLIs you already have — moa starts them, it does not reimplement them. It adds a Go daemon and a web view, nothing else.
- **The session outlives the window.** A Go daemon owns every session, so closing moa, or updating it, does not stop the agent. Open it again and the conversation is still there.
- **Everything the work needs, beside the work.** The project's files, its git state, a browser for the dev server, the conversation itself — in the same window, not in four others.
- **It grows with what I need.** Every feature here started as something that annoyed me that day. That is also why [IDEAS.md](IDEAS.md) exists: things that are not being built yet are written down, not built.

This is a personal tool, built in the open. It is not trying to be anyone's product.

## What it does

<table>
<tr>
<td width="44%" valign="top">

### Ask, and watch it work

A tab is a session: **claude**, **Antigravity**, **opencode**, or just a shell. Type the task in the chat bar and the work comes back as a conversation — the files it read, the edits it made as a diff you can read, the command it ran, and what it says at the end.

One window for every provider you pay for, each keeping its own history, models and rate limits.

[docs/features/chat.md](docs/features/chat.md)

</td>
<td width="56%">
  <img src="docs/assets/readme/ask.svg" width="100%" alt="A task typed into moa's chat bar, then the agent reading a file, editing it, showing the diff and running the tests">
</td>
</tr>

<tr>
<td width="44%" valign="top">

### Chat or Terminal, one session

The same session, two ways to look at it. **Chat** is the conversation rebuilt: turns, diffs, tool calls, images. **Terminal** is the agent's own screen, exactly as it draws it, for the moments the formatting is in the way.

Switching does not restart anything, and there is **one chat bar** in both.

[docs/features/tabs.md](docs/features/tabs.md)

</td>
<td width="56%">
  <img src="docs/assets/readme/views.svg" width="100%" alt="The same moa session switched from the Chat view to the Terminal view and back, with one chat bar below both">
</td>
</tr>

<tr>
<td width="44%" valign="top">

### Point at the bug, not at the file

A browser lives in the window, on your own dev server — moa finds its port by itself. Emulate a visitor's screen **and their browser zoom**, so the layout you check is the one they get.

Then **point at the thing that is wrong**. The element goes to the chat bar as a chip the agent can read: its selector, its styles, its markup and a picture of it. Console errors go the same way.

[docs/features/browser.md](docs/features/browser.md)

</td>
<td width="56%">
  <img src="docs/assets/readme/pick.svg" width="100%" alt="The pointer outlining a pricing card on the dev server inside moa's browser, clicking it, and the element arriving in the chat bar as a chip">
</td>
</tr>

<tr>
<td width="44%" valign="top">

### Five looks, one layout

Glass, Frosted, Graphite, Floating and OLED. The regions never move; only the surfaces change — and the editor's colours are the same tokens as the chat's code blocks, so one pick restyles the whole window.

[docs/features/ui.md](docs/features/ui.md)

</td>
<td width="56%">
  <img src="docs/assets/readme/themes.svg" width="100%" alt="moa's window moving through its five looks while the layout stays exactly where it was">
</td>
</tr>
</table>

### And the rest

| | |
|---|---|
| **The project's files, and a real editor** | The rail's Folder view is the folder of the tab that is open: one directory read at a time, with what git says on every entry. A file opens in the work area in CodeMirror 6 — colour, folding, find — and a save onto a file the agent moved on is refused rather than winning. [files.md](docs/features/files.md) |
| **Git, where the work is** | Branch and switcher, pull and push with their counts, the changed files with a tick each, the commit and the history — in the rail, and as one line over the chat bar for the moment you want it. [git.md](docs/features/git.md) |
| **Cards for what the agent waits on** | A question, a permission, a menu — read off the agent's own screen and shown as a card over the chat bar, never as a second input. moa never answers a safety prompt for you. [prompts.md](docs/features/prompts.md) |
| **Usage you can see** | What is left of each provider's window, in the sidebar's foot and in a menu. [sidebar.md](docs/features/sidebar.md) |
| **The chat bar** | `/` for the agent's own commands, `@` for the project's files, attachments, model and effort and permission-mode chips. [chatbar.md](docs/features/chatbar.md) |
| **Agents can use moa** | A small kit of `moa_daemon` commands the agent in a tab is told about at launch — opening a page in the Browser pane, taking a screenshot, reading the console. `moa_daemon guide` prints exactly what they are told. [agents.md](docs/system/agents.md) |

## Install

Built from source. You need [Go 1.26+](https://go.dev/dl/), [Node](https://nodejs.org) and the [Wails v3 CLI](https://v3.wails.io).

```bash
git clone https://github.com/moaibad/moa-terminal && cd moa-terminal
wails3 task install
```

On macOS that puts `moa.app` in `~/Applications` and the daemon in `~/.moa/bin`; on Windows, `~/.moa/bin` plus a Start Menu shortcut. The Homebrew formula installs the same v3 binary as `wails`, so on a Mac every command below is `wails task …`.

| Command | What it does |
|---|---|
| `wails3 task dev` | Dev mode with UI hot reload. Its data lives in `~/.moa/dev`, with a daemon of its own |
| `wails3 task build` | `moa` and `moa_daemon` in `build/bin` (plus `moa.app` on macOS) |
| `wails3 task test` | `go vet`, `go test ./...`, `svelte-check` and the UI unit tests |
| `moa_daemon uninstall` | Removes what moa placed outside `~/.moa`, then `~/.moa` itself. Lists it all first, without `--yes` |

Agents are **not** bundled: moa runs the `claude`, `agy` and `opencode` you already have on your PATH, with your own config and your own subscription. It never asks for an API key, and it stores none.

## How it is put together

A **Go daemon** (`moa_daemon`) owns the sessions, the PTYs and everything read from them. A **Wails v3** window (`moa`) draws them with **Svelte 5**. They talk over one local WebSocket with a random port and token, in a protocol that is only ever added to.

Everything of moa's own lives under `~/.moa`: its config, its sessions' generated settings, its state. It does not write into your project folders unless you ask it to, from the folder panel, in the folder of the session doing it.

```
cmd/moa            the window          cmd/moa_daemon   the daemon
core/<domain>      one folder per domain (sessions, providers, transcript, files, git, browser, …)
daemon/ + proto/   the wire between them       app/   the window's native side
ui/src/modules/<domain>                        docs/  one file per topic
```

One domain is one folder in `core/`, one line in the daemon's module list, and one folder under `ui/src/modules/`. Adding a feature adds a folder and a line; removing one deletes both. The rules are in [AGENTS.md](AGENTS.md), and the design is in [docs/](docs/README.md) — one file per topic, kept current with the code.

## Documentation

[docs/overview.md](docs/overview.md) is the summary and the decisions that hold everywhere; [docs/README.md](docs/README.md) indexes the rest — how each provider is run, every message on the wire, and one file per feature.
