# Discord presence

While sessions run, moa can show them on the user's Discord profile ("Playing moa"). Off until turned on in Settings → Discord presence; the choice is per machine (`state/discord.json`).

- **Transport:** the Discord desktop app's local RPC, never Discord's servers: `discord-ipc-0…9` as a Unix socket (`$XDG_RUNTIME_DIR`, `$TMPDIR`, `/tmp`, and the Flatpak/Snap folders inside them) or a Windows named pipe, opened for overlapped I/O so the reply reader never blocks a write. Frames are an 8-byte header (opcode, length; little-endian) and JSON: a handshake with moa's application id (`discord.ClientID`, not a secret), then `SET_ACTIVITY` with the daemon's pid, so Discord drops the presence by itself when the daemon exits.
- **What it shows:** the tab the window shows (`discord.focus`), else the session that printed last. *Details:* "Working on <project>", the conversation's title, or "Using moa", as the user chose; a project on the hidden list is never named. *State:* the busiest tab's state (waiting for you > working > idle; terminals have none) and the number of sessions. The timer starts at the oldest running session. The large image is `moa`; the small one is the provider's (`claude`, `opencode`, `agy`, `terminal`) with the model as its tooltip. Up to two link buttons. Nothing running: the presence is cleared.
- **Pace:** checked every 2 s; a change goes out at most every 15 s (Discord takes 5 updates per 20 s). A tab's state counts only once it has lasted 5 s, so a working/idle flicker never reaches Discord. Discord closed: retried every 30 s, silently; the dialog says so.
- **State:** waiting = an open prompt or a hook's "needs input" (`prompts.Module.Waiting`), working = the rename's busy signal; both are injected in `modules.go`, so `core/discord` imports neither.
- A dev daemon never connects: two daemons would fight over one presence.
- The dialog's preview is the daemon's own `Build` output, so it is exactly what friends see.
