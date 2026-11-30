# moa docs

One file per topic, each saying how that part works and why. Open the one your work touches; [PLAN.md](PLAN.md) is the summary and the decisions that hold everywhere.

| Doc | What it covers |
|---|---|
| [PLAN.md](PLAN.md) | What moa is, and the locked decisions (OS, stack, data, permissions) |
| [architecture.md](architecture.md) | The window, the daemon and the agents, what the daemon guarantees, the source layout |
| [protocol.md](protocol.md) | Every daemon ↔ window message (additive only) |
| [data.md](data.md) | `~/.moa`: its folders and `config.json` |
| [providers.md](providers.md) | How claude, agy and opencode are run: flags, ids, history, transcript, usage |
| [agents.md](agents.md) | What agents are told (the agent kit, `moa_daemon guide`, agy's plugin), what moa places outside `~/.moa`, uninstall |
| [sidebar.md](sidebar.md) | The rail, Sessions and Projects, history with rename and delete, usage |
| [tabs.md](tabs.md) | Tabs, the Terminal tab, the terminal view |
| [chat.md](chat.md) | The chat view: turns, diffs, tools, images, rewinds |
| [chatbar.md](chatbar.md) | The composer: sending, Stop, model/effort/mode chips, "/" and "@", attachments |
| [prompts.md](prompts.md) | Cards for what the agent waits on, and how the daemon reads the screen before it types |
| [browser.md](browser.md) | The Browser pane: native views, ports, toolbar, picking, agents driving it |
| [ui.md](ui.md) | Themes, popup surfaces, the frameless window, shortcuts |
| [discord.md](discord.md) | Discord presence |
| [build.md](build.md) | Build and dev tasks, and what was verified |
| [findings.md](findings.md) | What spikes and bugs showed, and what moa does because of it |

Rules for writing them are in [AGENTS.md](../AGENTS.md). A new feature with behaviour worth explaining gets its own file and a row here; a change to an existing one updates its file.
