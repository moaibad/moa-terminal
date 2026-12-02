# moa — overview

> Status: **Version 0 is implemented** (2026-11-28). This file is the summary and the decisions that hold; how each part works is in the topic docs listed in [README.md](README.md). Ideas for later live in [IDEAS.md](../IDEAS.md); development rules in [AGENTS.md](../AGENTS.md).

## 1. Summary

`moa` is a lightweight personal desktop app that runs several CLI agent sessions (**claude, agy, opencode**) in tabs. Each tab shows a **Chat** view (formatted) or a **Terminal** view (xterm). There is **one input — the chat bar** — in both views. Sessions belong to a **Go daemon**, so they survive closing the window or updating the app.

### Locked decisions
| Topic | Decision |
|---|---|
| Target OS | **Windows 11 x64** and **macOS 11+** (arm64/amd64). OS-specific code lives in `*_windows.go` / `*_unix.go`; Linux is not a target but is not broken on purpose |
| Core | Go |
| Desktop shell | **Wails v3.1.x** (`wails3`; Homebrew installs it as `wails`), WebView2 on Windows, WKWebView on macOS |
| UI | **Svelte 5 (runes) + TypeScript + Vite**, no SvelteKit |
| Terminal | xterm.js: `@xterm/xterm`, `addon-fit`, `addon-webgl`, `addon-web-links` |
| Chat rendering | `marked` + `dompurify` + `highlight.js` |
| PTY | `github.com/aymanbagabas/go-pty` (ConPTY on Windows, a Unix PTY on macOS) |
| Transport | WebSocket on `127.0.0.1`, random port + token (`github.com/coder/websocket`) |
| Providers | claude, agy, opencode (opencode uses the user's own config, e.g. 9router) |
| Permissions | per-profile `skipPermissions`, **default true** |
| moa data | **everything of moa's own under `~/.moa`**, nothing of it in a project folder; the user's own files only where they asked, in the session's own project folder |
| Binaries | `moa.exe` + `moa_daemon.exe` on Windows; `moa.app` (with `moa` and `moa_daemon` inside `Contents/MacOS`) on macOS |
| Language | English everywhere in the product and docs |
