# Protocol v1 (additive only)

The daemon and the window talk over one WebSocket for control and one per session for its terminal. Messages are only ever added, never changed or removed.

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
| `history.list` | `{projectId, profileId, limit?, query?, auto?}` | `[{id, title, updatedAt}]` — `auto` marks a refresh nobody asked for, answered from the cache while an agy agent works in the folder |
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
| `prompts.get` / `prompts.answer` / `prompts.dismiss` | `{id}` / `{sessionId, promptId, optionId?, text?, answers?}` / `{id}` | A prompt with `questions` (a form) is answered whole with `answers`: per question, the option labels picked and any typed text |
| `discord.get` / `discord.set` | – / `{enabled, show, hideModel?, hideState?, modelIn?, sessions?, sessionCount?, elapsedOffset?, modelName?, provider?, harnessName?, harnessIn?, showIdle?, detailsText?, hiddenProjects[], buttons[{label, url}]}` | `{settings, status{state, user?, error?}, preview?}` |
| `discord.focus` | `{sessionId}` (the tab on screen, "" for none) | – |
| events | | `session.created/updated/removed`, `usage.updated`, `transcript.update`, `prompts.update`, `discord.updated` |

PTY stream: `GET /ws/session/{id}?token=` — binary frames both ways (replay first), plus a JSON text frame `{"type":"resize","cols","rows"}`.
Ingest: `POST /ingest?kind=hook|statusline&session=<moa id>` with header `X-Moa-Token`; the body is the agent's original JSON.
