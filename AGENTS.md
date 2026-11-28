# AGENTS.md — aturan pengembangan moa

`moa` adalah aplikasi desktop pribadi yang ringan untuk menjalankan banyak sesi CLI agent (claude, agy, opencode) dalam tab. Setiap tab bisa tampil sebagai **Chat** atau **Terminal**, dengan satu chat bar yang sama. Sesi dipegang daemon Go (`moa_daemon.exe`), jendelanya Wails (`moa.exe`).
Rencana lengkap ada di [docs/PLAN.md](docs/PLAN.md). Ide yang belum dikerjakan dicatat di [IDEAS.md](IDEAS.md), jangan langsung dikerjakan.

## Stack (terkunci)
- Go (lihat `go.mod`), **Wails v3.1.x** (`wails3`), WebView2. Target: **Windows 11 x64**.
- UI: **Svelte 5 (runes) + TypeScript + Vite**, tanpa SvelteKit. Terminal: xterm.js (`@xterm/*`). Chat: `marked` + `dompurify` + `highlight.js`.
- PTY: `github.com/aymanbagabas/go-pty` (ConPTY). WebSocket: `github.com/coder/websocket`.

## Perintah
| Perintah | Fungsi |
|---|---|
| `wails3 task dev` | mode dev (hot reload UI). Data di `~/.moa/dev`, daemon terpisah dari stable |
| `wails3 task build` | `build/bin/moa.exe` + `build/bin/moa_daemon.exe` |
| `wails3 task test` | `go test ./...` + `svelte-check` — **wajib dijalankan setelah setiap edit** |
| `wails3 task install` | pasang build stable ke `~/.moa/bin` + shortcut Start Menu |

**Uji UI di browser:** jalankan daemon dev (`MOA_HOME=<folder tes>`, `build/bin/moa_daemon.exe serve --dev`) dan `npm --prefix ui run dev`. Lalu buka `http://localhost:9245/?daemon=ws://127.0.0.1:<port>&token=<token>` (port dan token ada di `<MOA_HOME>/state/daemon.json`). Pakai folder tes dengan `skipPermissions: false`, dan **jangan pernah** menjawab dialog keamanan agent (bypass/trust) atas nama user.

## Struktur
```
cmd/moa            app Wails (tipis)          cmd/moa_daemon   daemon + subcommand hook/statusline
core/<domain>      logika, satu folder = satu domain (config, launcher, providers, sessions, history,
                   usage, transcript, prompts, acp, home, logging)
daemon/ (+rpc/)    transport: HTTP/WS, token, lifecycle, router modul
client/            klien daemon      app/   service Wails      proto/   kontrak daemon ↔ UI
ui/src/core        rpc, stream, komponen dasar      ui/src/modules/<domain>   UI per domain
```

## Aturan modular
1. **Satu domain = satu folder** di `core/`, plus `proto/<domain>.go` dan `ui/src/modules/<domain>/` kalau ada UI-nya.
2. Modul Go mengimplementasikan `rpc.Module` (`Name()`, `Register(*rpc.Router)`). Nama pesan diberi awalan domain (`session.create`, `history.list`).
3. Dependensi satu arah: `transcript/prompts/history/usage/sessions → providers → acp/launcher/config → home/logging`. `daemon/` dan `proto/` **tidak boleh** meng-import `core/`.
4. **Tambah fitur** = folder baru + 1 baris di `cmd/moa_daemon/modules.go` (+ `ui/src/core/modules.ts`). **Buang fitur** = hapus folder dan baris itu.
5. **Tambah provider** = `core/providers/<nama>/` + 1 baris di `core/providers/registry/registry.go`. Capability (history, usage, transcript, prompts) bersifat opsional.

## Aturan kode
- Kode khusus OS di `*_windows.go` / `*_unix.go`. File ≤ ~400 baris. Dilarang nama `utils`, `helpers`, `common`.
- Komentar menjelaskan **kenapa**, bukan apa.
- **Svelte 5 runes saja:** `$state`, `$derived`, `$effect`, `$props`, `onclick`; state bersama di file `.svelte.ts`. **Dilarang:** `export let`, `$:`, `on:click`, `createEventDispatcher`, store `writable` untuk state baru. Logika non-UI ditaruh di file `.ts` biasa.
- Parser untuk format internal (jsonl claude, output agy, API opencode) **wajib mengabaikan tipe/field yang tidak dikenal**, tidak boleh crash.

## Larangan
- moa **tidak pernah menulis file ke folder proyek user**. Semua data moa ada di `~/.moa` (atau `MOA_HOME`).
- Protokol daemon ↔ UI **hanya boleh bertambah**: jangan mengubah atau menghapus pesan/field yang sudah ada.
- API key tidak boleh ditulis di config moa. Pakai `${env:NAME}`.
- Aksi berbahaya di UI (tutup tab yang masih jalan, kill) wajib konfirmasi.
- Bypass izin agent hanya lewat opsi `skipPermissions` per profil, jangan di-hardcode.
