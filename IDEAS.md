# IDEAS.md

Ideas that are **not** being built yet. Write them down here first; don't implement them right away.

## Features
- "Add project" button with a folder picker (today projects are added in `config.json`)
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
- macOS support + CI builds

## Follow-ups from V0
- Better "waiting for input" detection for agy (today: bottom-of-screen markers + the manual key strip)
- Structured prompts for claude permission requests (when `skipPermissions: false`) and plan approval — verify the key mapping first
- AskUserQuestion with several questions / multi-select as a structured prompt
- Window RAM (~230 MB private, mostly WebView2): drop xterm instances of tabs not viewed for a while, or a native Go UI later
- JS bundle ~720 KB: split highlight.js / xterm-webgl with dynamic imports
