# IDEAS.md

Ideas that are **not** being built yet. Write them down here first; don't implement them right away.

## Features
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
- CI builds (Windows + macOS) and signed, notarised macOS releases

## Chat view ideas
- Switch the permission mode without a restart (Shift+Tab, checked on screen)
- Plugin commands (claude) in the "/" menu
- Fold a turn's steps into one line ("Worked for 12s · 4 tools · 2 files edited") with the answer under it
- "Your messages" outline beside the conversation
- Edit a sent message (rewind)

## Follow-ups from V0
- Better "waiting for input" detection for agy (today: bottom-of-screen markers)
- Structured prompts for claude permission requests (when `skipPermissions: false`) and plan approval — verify the key mapping first
- AskUserQuestion with several questions / multi-select as a structured prompt
- Window RAM (~230 MB private, mostly WebView2): drop xterm instances of tabs not viewed for a while, or a native Go UI later
- JS bundle ~720 KB: split highlight.js / xterm-webgl with dynamic imports
