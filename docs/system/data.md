# moa's data: `~/.moa`

Everything moa keeps, and the config file. What moa places outside this folder is in [agents.md](agents.md#what-moa-places-outside-moa).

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
│                   footprint.json (what moa placed outside .moa, see docs/system/agents.md), agy-plugin\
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
