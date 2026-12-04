# moa docs

One file per topic, each saying how that part works and why. Start with [overview.md](overview.md) (what moa is, and the decisions that hold everywhere), then open the file your work touches.

## [system/](system/): how moa works inside

| Doc | What it covers |
|---|---|
| [architecture.md](system/architecture.md) | The window, the daemon and the agents, what the daemon guarantees, the source layout |
| [protocol.md](system/protocol.md) | Every daemon ↔ window message (additive only) |
| [data.md](system/data.md) | `~/.moa`: its folders and `config.json` |
| [providers.md](system/providers.md) | How claude, agy and opencode are run: flags, ids, history, transcript, usage |
| [agents.md](system/agents.md) | What agents are told (the agent kit, `moa_daemon guide`, agy's plugin), what moa places outside `~/.moa`, uninstall |

## [features/](features/): what the user sees and uses

| Doc | What it covers |
|---|---|
| [sidebar.md](features/sidebar.md) | The rail, Sessions and Projects, history with rename and delete, usage |
| [tabs.md](features/tabs.md) | Tabs, the Terminal tab, the terminal view |
| [chat.md](features/chat.md) | The chat view: turns, diffs, tools, images, rewinds |
| [chatbar.md](features/chatbar.md) | The composer: sending, Stop, model/effort/mode chips, "/" and "@", attachments |
| [prompts.md](features/prompts.md) | Cards for what the agent waits on, and how the daemon reads the screen before it types |
| [files.md](features/files.md) | The Folder panel's Files tab: the tree, making and renaming, the file open in the work area |
| [git.md](features/git.md) | The Folder panel's Git tab and the branch strip: branch, pull, push, stage, commit |
| [browser.md](features/browser.md) | The Browser pane: native views, ports, toolbar, picking, agents driving it |
| [canvas.md](features/canvas.md) | The design canvas: folders of HTML frames, the board, its server, what the agent may do |
| [ui.md](features/ui.md) | Themes, popup surfaces, the frameless window, shortcuts |
| [discord.md](features/discord.md) | Discord presence |

## [dev/](dev/): building and the history behind it

| Doc | What it covers |
|---|---|
| [build.md](dev/build.md) | Build and dev tasks, and what was verified |
| [findings.md](dev/findings.md) | What spikes and bugs showed, and what moa does because of it |

Rules for writing them are in [AGENTS.md](../AGENTS.md). A new feature with behaviour worth explaining gets its own file in the folder it belongs to and a row here; a change to an existing one updates its file.
