# Build, dev and verification

## Tasks

| Task | |
|---|---|
| `wails3 task dev` | dev daemon + `wails3 dev` with `MOA_HOME=~/.moa/dev` |
| `wails3 task build` | `build/bin/moa.exe` + `moa_daemon.exe` |
| `wails3 task test` | `go vet` + `go test ./...` + `svelte-check` |
| `wails3 task install` | copy to `~/.moa/bin`, Start Menu shortcut; a locked `moa_daemon.exe` is skipped (the old daemon keeps serving) |

## Verification done

- Go unit tests (config, launcher, providers' parsers, sessions incl. real ConPTY echo, daemon auth/ingest) and `svelte-check`.
- End-to-end through the daemon with the real claude, agy and opencode: create, stream, chat, transcript, history, resume, usage.
- UI in a browser against a `--dev` daemon: chat view, Chat/Terminal toggle, structured prompt + custom answer, key strip, no false menu detection on agent text, collapsible sidebar, close with confirmation, resume from history.
- Native app: starts the daemon (~0.7 s), keeps WebView2 data in `~/.moa`, sessions survive closing the window, idle shutdown without orphan agents, dev and stable separated.
- Memory: `moa.exe` + WebView2 ≈ **230 MB private** with 3 sessions (target ~200 MB not met; WebView2's baseline dominates), daemon ≈ 58 MB, the agents themselves ≈ 1.3 GB.
