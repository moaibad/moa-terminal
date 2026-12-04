<h1 align="center">
  <img src="build/appicon.png" width="66" height="66" align="middle" alt="">
  &nbsp;moa-terminal
</h1>

<p align="center">
  A light, multi-provider terminal for the coding agents you already pay for.<br>
  <strong>claude, Antigravity and opencode in tabs, each with its own chat, terminal, file tree, git and browser.</strong>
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
  <img src="docs/assets/readme/ask.svg" width="860" alt="moa: three project folders in the sidebar with the conversations each has had, a new Claude session started in one of them, and the answer arriving as a conversation with its diff">
</p>

<sub>Every pixel of moa in these clips is the app itself, driven step by step and photographed as it ran; the pointer, the click, the slow lean and the window frame macOS puts around it are drawn on top, the pointer from the very coordinates each click was sent to. The project, the conversation and the results are a scenario, not anyone's work. In the Browser pane clip the pane, its toolbars and the element picker are moa's own; the page they show is a stand-in, because the web view that pane uses exists only in moa's native window.</sub>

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
<td width="42%" valign="top">

### Ask, and read what came back

A tab is a session: **claude**, **Antigravity**, **opencode**, or just a shell. Ask in the chat bar, and the work comes back as a conversation you can open up — the files it read, the edit it made as a **diff you can read**, the command it ran, and what it says at the end.

Every provider in one window, each keeping its own history, models and rate limits.

[docs/features/chat.md](docs/features/chat.md)

</td>
<td width="58%">
  <img src="docs/assets/readme/ask.svg" width="100%" alt="moa: three project folders in the sidebar with the conversations each has had, a new Claude session started in one of them, and the answer arriving as a conversation with its diff">
</td>
</tr>

<tr>
<td width="42%" valign="top">

### Chat or Terminal, one session

The same session, two ways to look at it. **Chat** is the conversation rebuilt: turns, diffs, tool calls, todo lists, images. **Terminal** is the agent's own screen, exactly as it draws it, for the moments the formatting is in the way.

Switching restarts nothing, and there is **one chat bar** in both. A second agent is one click away in the same folder — Antigravity, opencode, or a plain shell — each in its own tab.

[docs/features/tabs.md](docs/features/tabs.md)

</td>
<td width="58%">
  <img src="docs/assets/readme/views.svg" width="100%" alt="One moa session shown as a rebuilt conversation, then as the agent's own terminal, then Antigravity, opencode and a shell opening in tabs of their own projects">
</td>
</tr>

<tr>
<td width="42%" valign="top">

### Point at the bug, not at the file

A browser lives in the window, on your own dev server — moa finds its port by itself. Emulate a visitor's screen **and their browser zoom**, so the layout you check is the one they get.

Then **point at the thing that is wrong**. moa outlines it on the page, names it, and hands that exact element to the agent as a chip in the chat bar: its selector, its styles, its markup and a picture of it. You say what should change, and the next answer is about that element. Console errors go the same way.

[docs/features/browser.md](docs/features/browser.md)

</td>
<td width="58%">
  <img src="docs/assets/readme/browser.svg" width="100%" alt="moa's Browser pane on a dev server page: a phone screen and a visitor's zoom, then an element picked on the page, handed to the chat bar as a chip, and a follow-up prompt that the agent answers">
</td>
</tr>

<tr>
<td width="42%" valign="top">

### The folder, and a real editor

The rail's **Folder** view is the folder of the tab that is open: one directory read at a time, with what git says on every entry, and a folder carrying the roll-up of what is below it.

A file opens in the work area, not the sidebar — **CodeMirror 6** with colour, folding, find and a proper undo. The agent edits the same files, so the view re-reads them while it shows and refuses a save onto a file that moved on.

[docs/features/files.md](docs/features/files.md)

</td>
<td width="58%">
  <img src="docs/assets/readme/files.svg" width="100%" alt="moa's Files tab opening src, then src/lib, then theme.ts in a syntax-coloured editor in the work area">
</td>
</tr>

<tr>
<td width="42%" valign="top">

### Git, where the work is

Branch and switcher, pull and push with their counts, the files the agent just changed with a tick each, the commit, and the history — in the rail, and as one line over the chat bar for the moment you actually want it.

Pull is `--ff-only` on purpose. Discard asks first, and says that it cannot be undone.

[docs/features/git.md](docs/features/git.md)

</td>
<td width="58%">
  <img src="docs/assets/readme/git.svg" width="100%" alt="moa's Git tab: the branch menu, the three files the agent changed, staged and committed, and the new commit in the history">
</td>
</tr>

<tr>
<td width="42%" valign="top">

### Five looks, one layout

Glass, Frosted, Graphite, Floating and OLED. The regions never move; only the surfaces change — and the editor's colours are the same tokens as the chat's code blocks, so one pick restyles the whole window.

[docs/features/ui.md](docs/features/ui.md)

</td>
<td width="58%">
  <img src="docs/assets/readme/themes.svg" width="100%" alt="moa's window in its Glass, Frosted, Graphite, Floating and OLED looks, with the layout unchanged">
</td>
</tr>

<tr>
<td width="42%" valign="top">

### On your profile, if you want it

While sessions run, moa can put them on your Discord profile: the project or the conversation's title, how the agent is doing, the model, how many sessions, how long they have been going. Every part is yours to set or leave out, and a project on the hidden list is **never named**.

The dialog previews what friends would see, built by the daemon itself, so it is exactly what goes out. Off until you turn it on.

[docs/features/discord.md](docs/features/discord.md)

</td>
<td width="58%">
  <img src="docs/assets/readme/discord.svg" width="100%" alt="moa's Discord presence dialog: the switch turned on, a live preview of what friends see, and the first line changed from the project to the conversation title and then to the user's own words">
</td>
</tr>
</table>

### And the rest

| | |
|---|---|
| **Sessions and projects** | Every conversation of every provider in one list, newest first, with a filter; or a tree of your project folders, each with what has been asked in it, whichever agent was asked. A past conversation reopens where it was. [sidebar.md](docs/features/sidebar.md) |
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
