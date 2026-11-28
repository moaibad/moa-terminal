# moa — Rencana Implementasi Versi 0 (Windows)

> Status: **Versi 0 sudah diimplementasikan (2026-11-28).** Lihat "Status implementasi" di bawah untuk hasil uji dan penyimpangan dari rencana.

## Status implementasi (2026-11-28)

**Selesai dan sudah diuji:**
- **E2E lewat daemon dengan CLI sungguhan:** claude, agy, opencode (buat sesi, stream PTY, chat lewat input, transcript, riwayat, resume, usage).
- **UI** diuji di browser terhadap daemon `--dev`, dan **app native** (Wails) diuji lewat koneksi daemon dan polling usage:
  - chat view (markdown, blok kode, tool, diff);
  - toggle Chat/Terminal dan terminal xterm;
  - popup terstruktur (AskUserQuestion claude) dan popup generik;
  - chat bar tertahan saat ada menu;
  - sidebar disembunyikan, tutup tab dengan konfirmasi, resume dari riwayat.
- **Ketahanan:**
  - sesi tetap hidup saat jendela ditutup, dan app yang dibuka lagi memakai daemon yang sama;
  - daemon keluar sendiri ±60 detik setelah tanpa sesi dan tanpa jendela;
  - tidak ada proses agent yatim (Job Object).
- **Data:** WebView2 disimpan di `~/.moa/state/webview`; dev dan stable terpisah (`~/.moa/dev`).
- **Performa:**
  - daemon siap dalam ~0,7 detik;
  - `moa.exe` + WebView2 sekitar **230 MB private** (~390 MB working set) dengan 3 sesi;
  - daemon sekitar 58 MB private;
  - agent sendiri sekitar 1,3 GB untuk 3 sesi.

  **Target ~200 MB tidak tercapai.** Baseline WebView2 sudah sekitar 200 MB. Langkah yang sudah diambil: xterm dibuat lazy per tab, fitur Edge yang tidak perlu dimatikan, dan WebGL hanya di tab aktif.

**Penyimpangan dari rencana (berdasarkan temuan saat implementasi):**
1. **Popup claude:** `tool_use` AskUserQuestion baru ditulis ke transcript **setelah** dijawab, jadi prompt terstruktur diambil dari hook `PreToolUse` / `PostToolUse` (matcher `AskUserQuestion`), bukan dari transcript.
2. **Transcript agy:** setiap load memakai **proses `agy acp` sekali-pakai**, dan `session/close` dilarang (lihat S3).
3. **Chat bar ditahan** selama ada menu/dialog di layar. Tanpa ini, Enter bisa memilih opsi default. Kejadian nyata saat tes: dialog trust agy untuk `D:\Code\moa` tersetujui oleh Enter.
4. **Peringatan "Bypass Permissions" claude dan dialog trust agy tidak pernah dijawab otomatis.** User menjawabnya sendiri lewat popup generik atau terminal.
5. **Tidak ada installer NSIS:** `wails3 task install` menyalin ke `~/.moa/bin` dan membuat shortcut Start Menu.
6. **UI bisa dites di browser biasa:** `npm --prefix ui run dev`, lalu buka `http://localhost:9245/?daemon=ws://127.0.0.1:<port>&token=<token>` dengan daemon `--dev` (port dan token ada di `state/daemon.json`).

---

## 1. Ringkasan

`moa` adalah aplikasi desktop pribadi yang ringan untuk menjalankan banyak sesi CLI agent (**claude, agy, opencode**) dalam tab. Setiap tab bisa ditampilkan sebagai **Chat** (terformat) atau **Terminal** (xterm), dengan **satu chat bar yang sama** di kedua mode. Sesi dipegang **daemon Go**, jadi tetap hidup saat jendela ditutup atau aplikasi di-update.

### Keputusan yang dikunci
| Topik | Keputusan |
|---|---|
| Target OS | **Windows 11 x64 saja** (kode tetap Go yang portable) |
| Bahasa inti | Go (versi stabil terbaru dari winget) |
| Desktop shell | **Wails v3.1.x** (`wails3`), WebView2 |
| UI | **Svelte 5 (runes) + TypeScript + Vite**, tanpa SvelteKit |
| Terminal | xterm.js: `@xterm/xterm`, `addon-fit`, `addon-webgl`, `addon-web-links` |
| Render chat | `marked` + `dompurify` + `highlight.js` (core + bahasa umum, di-load lazy) |
| PTY | `github.com/aymanbagabas/go-pty` (ConPTY); cadangan `charmbracelet/x/conpty` |
| Transport | WebSocket `127.0.0.1` port acak + token (`github.com/coder/websocket`) |
| Provider V0 | claude, agy, opencode (opencode memakai 9router lewat config milik user) |
| Izin | `skipPermissions` per profil, **default true** |
| Data moa | **semua di `C:\Users\acerf\.moa\`**; moa tidak pernah menulis ke folder proyek |
| Binary | `moa.exe` (jendela) + `moa_daemon.exe` (daemon) |
| Tooling dev | tanpa MCP dan tanpa tool tambahan; `task` (Taskfile bawaan wails3) |

---

## 2. Fitur Versi 0

**Proyek & sesi**
1. Daftar proyek di sidebar (dari config), dengan tombol **Buka folder config** dan **Muat ulang**. Proyek yang foldernya hilang diberi tanda.
2. Pilihan profil: Claude / Antigravity / OpenCode.
3. **Baru** dan **Lanjutkan** (`--continue`).
4. **Riwayat per proyek** (10 terakhir + dialog **Semua riwayat** dengan filter) dan **resume** untuk ketiga provider. Kalau sesinya sudah terbuka, tab-nya yang difokuskan.
5. **Sisa usage:** claude (5 jam + mingguan) dan agy (per grup model). opencode tidak.
6. Bypass izin per profil (default nyala).

**Tampilan**

7. Banyak tab, pindah dengan `Ctrl+Tab` / `Ctrl+Shift+Tab`.
8. **Dua mode output per tab: Chat | Terminal** (toggle di kanan atas, **tab baru default Chat**).
9. **Chat bar yang sama di kedua mode:** Kirim, **Stop**, dan tombol keyboard.
10. **Popup input di atas chat bar:**
    - **terstruktur:** pertanyaan dengan pilihan, izin, persetujuan plan;
    - **generik:** potongan layar dan tombol `↑ ↓ Enter Esc 1–9`.
11. Sidebar bisa disembunyikan (`Ctrl+Shift+B`) dan berubah jadi strip inisial proyek.
12. Terminal: warna, resize, link bisa diklik, copy/paste ala Windows Terminal. Area terminal bisa diklik untuk mengetik langsung.
13. Tutup tab dengan konfirmasi. Tab yang sudah selesai diberi tanda, dengan tombol **Jalankan lagi** / **Tutup**.
14. Tema gelap.

**Ketahanan**

15. Sesi tetap hidup saat jendela ditutup. Tab dan output kembali saat dibuka.
16. Update aplikasi (`task install`) tidak mematikan sesi.
17. Banner **Daemon terputus · Hubungkan ulang**.

**Di balik layar**

18. Semua file moa di `~/.moa\`. Dev dan stable terpisah.
19. Environment variable dibaca ulang dari registry setiap kali sesi dibuat.

**Di luar V0 (`IDEAS.md`):** indikator status + notifikasi OS, tombol aksi cepat, tab yang diingat setelah reboot, tema terang, cari teks di terminal, tambah proyek lewat UI, tray icon, auto-update, CLI (`cmd/moa_cli` + `client/`), usage opencode/9router, provider generic, Mac.

---

## 3. Arsitektur

```
┌──────────────── moa.exe (Wails) ────────────────┐         ┌──────────── moa_daemon.exe ────────────┐
│ app/  EnsureDaemon, OpenConfigFolder, OpenURL   │         │ daemon/  HTTP+WS, token, lifecycle     │
│ ui/   Svelte: sidebar, tabs, chat, terminal     │──WS────▶│ daemon/rpc  router modul               │
│       xterm (selalu hidup per tab, juga di Chat)│ 127.0.0.1│ core/  config · launcher · providers   │
└─────────────────────────────────────────────────┘ + token │        sessions(pty) · history · usage │
                                                            │        transcript · prompts · acp      │
   claude ──hooks/statusLine──▶ moa_daemon hook|statusline ─▶│                                        │
                                                            └─┬──────────────┬──────────────┬────────┘
                                                              ▼              ▼              ▼
                                                        PTY: claude     PTY: agy      PTY: opencode --port
                                                                       + agy acp       (API TUI)
```

Prinsip:
- **Daemon memegang semua proses dan state sesi.** Jendela hanya menampilkan. Frontend terhubung langsung ke daemon.
- **Output selalu berasal dari PTY.** Mode Chat hanyalah tampilan terstruktur (transcript) dari sesi yang sama, jadi berpindah mode tidak me-restart apa pun.
- **Input selalu lewat satu pintu:** `input.*` di daemon. Teks dari chat bar, tombol popup, dan keystroke terminal semuanya diterjemahkan oleh provider menjadi byte ke PTY, atau ke API provider (opencode).
- **Modular per domain:** satu folder di `core/` = satu domain, plus `proto/<domain>.go` dan `ui/src/modules/<domain>/`.

---

## 4. Struktur folder

```
moa/
├── AGENTS.md  CLAUDE.md  IDEAS.md  Taskfile.yml  go.mod  go.sum  .gitignore
├── docs/PLAN.md
├── cmd/
│   ├── moa/main.go                 app Wails (tipis)
│   └── moa_daemon/
│       ├── main.go                 subcommand: serve (default) | hook | statusline
│       ├── modules.go              ← DAFTAR MODUL AKTIF (1 baris per modul)
│       ├── hook.go                 stdin JSON hook claude → POST ke daemon
│       └── statusline.go           stdin JSON statusLine → POST ke daemon → cetak 1 baris
├── core/
│   ├── home/                       paths.go: MOA_HOME, bin/config/state/dev
│   ├── logging/                    logger.go: state/daemon.log, rotasi 5 MB
│   ├── config/                     module.go, model.go, load.go, defaults.go, envexpand.go
│   ├── launcher/                   resolve.go, lookpath_windows.go, userenv_windows.go, *_unix.go, testdata/
│   ├── acp/                        client.go (JSON-RPC stdio), types.go — klien ACP generik
│   ├── providers/
│   │   ├── api.go                  Provider + capability (lihat §7.4)
│   │   ├── registry.go
│   │   ├── claude/                 launch.go, settings.go, history.go, transcript.go, usage.go, prompts.go, input.go
│   │   ├── agy/                    launch.go, history.go, transcript.go, usage.go, input.go
│   │   └── opencode/               launch.go, api.go (HTTP+SSE ke TUI), history.go, transcript.go, prompts.go, input.go
│   ├── sessions/
│   │   ├── module.go  manager.go  session.go  ringbuffer.go  attach.go  input.go
│   │   └── pty/                    pty.go, job_windows.go, job_unix.go
│   ├── history/                    module.go, cache.go
│   ├── usage/                      module.go, poller.go, store.go
│   ├── transcript/                 module.go, model.go (Message/Block netral), feed.go
│   └── prompts/                    module.go, model.go (Prompt terstruktur), answer.go
├── daemon/
│   ├── server.go  auth.go  discovery.go  lifecycle.go  ingest.go (POST /hook, /statusline)
│   └── rpc/                        envelope.go, router.go, module.go, events.go
├── client/                         client.go (WS kontrol + POST ingest), discover.go
├── app/                            service.go, ensure_daemon.go, spawn_windows.go, window.go
├── proto/                          version.go, config.go, session.go, history.go, usage.go,
│                                   transcript.go, prompts.go, input.go
├── version/                        version.go (diisi lewat ldflags)
├── scripts/                        install.ps1
└── ui/
    ├── package.json  vite.config.ts  svelte.config.js  tsconfig.json  index.html
    └── src/
        ├── main.ts  App.svelte
        ├── core/                   rpc.ts, stream.ts, wails.ts, modules.ts, keymap.ts
        │   └── ui/                 Button, Dialog, Banner, Dropdown, Segmented, Icon
        ├── modules/
        │   ├── connection/         store.svelte.ts, ConnectionBanner.svelte
        │   ├── layout/             store.svelte.ts, Sidebar.svelte, SidebarRail.svelte, ViewToggle.svelte
        │   ├── profiles/           store.svelte.ts, ProfilePicker.svelte
        │   ├── projects/           store.svelte.ts, ProjectList.svelte, ProjectItem.svelte
        │   ├── history/            api.ts, HistoryList.svelte, HistoryDialog.svelte
        │   ├── usage/              store.svelte.ts, UsageBadge.svelte
        │   ├── tabs/               store.svelte.ts, TabBar.svelte, CloseTabDialog.svelte, ExitedNotice.svelte
        │   ├── terminal/           terminal.ts, TerminalView.svelte, keys.ts, webgl.ts, links.ts, screen.ts
        │   ├── chat/               store.svelte.ts, ChatView.svelte, Message.svelte, ToolCall.svelte, Thinking.svelte, markdown.ts
        │   ├── chatbar/            ChatBar.svelte, history.ts (riwayat ketikan ↑)
        │   └── prompts/            store.svelte.ts, StructuredPrompt.svelte, GenericPrompt.svelte, detect.ts
        └── styles/theme.css
```

---

## 5. Aturan pengembangan (isi `AGENTS.md`)

1. **Satu domain = satu folder** di `core/`, plus `proto/<domain>.go` dan `ui/src/modules/<domain>/` kalau ada UI-nya.
2. Modul Go mengimplementasikan `rpc.Module { Name() string; Register(r *rpc.Router) }`. Nama pesan diberi awalan domain (`session.*`, `history.*`).
3. Dependensi satu arah: `transcript/prompts/history/usage/sessions → providers → acp/launcher/config → home/logging`. `daemon/` dan `proto/` tidak meng-import `core/` (kecuali `cmd/` yang merangkai semuanya).
4. **Tambah fitur** = folder baru + 1 baris di `cmd/moa_daemon/modules.go` (+ 1 baris di `ui/src/core/modules.ts`). **Buang fitur** = hapus folder dan baris itu.
5. **Tambah provider** = `core/providers/<nama>/` + 1 baris di `registry.go`. Capability bersifat opsional.
6. Kode khusus OS di `_windows.go` / `_unix.go`. File ≤ ~400 baris. Dilarang `utils`, `helpers`, `common`. Komentar menjelaskan *kenapa*.
7. **Svelte 5 runes saja:** `$state`, `$derived`, `$effect`, `$props`, `onclick`, state bersama di `.svelte.ts`. Dilarang `export let`, `$:`, `on:click`, `createEventDispatcher`, dan `writable` untuk state baru. Logika non-UI di file `.ts`.
8. Setelah edit **wajib `task test`** (`go test ./...` + `svelte-check`).
9. Larangan: menulis ke folder proyek; mengubah atau menghapus pesan protokol yang sudah ada (**hanya boleh bertambah**); API key di config moa; parser format internal yang gagal karena tipe tak dikenal (**selalu abaikan yang tidak dikenal**).
10. Aksi berbahaya di UI (tutup tab yang masih jalan, kill) wajib konfirmasi.

---

## 6. Data moa: `C:\Users\acerf\.moa\`

```
.moa\
├── bin\            moa.exe, moa_daemon.exe
├── config\         (bisa jadi repo git privat)
│   ├── config.json
│   ├── claude\     settings.json, mcp.json, append-prompt.md   (opsional)
│   ├── agy\        settings.json                               (opsional)
│   └── opencode\   opencode.json                               (opsional; default pakai config user)
├── device.json     { "codeRoot": "D:\\Code", "binaries": { "claude": "", "agy": "", "opencode": "" } }
├── state\
│   ├── daemon.json     {pid, port, token, protocolVersion, startedAt}
│   ├── daemon.log
│   ├── ui.json         {sidebarCollapsed, lastProfileId}
│   ├── usage.json      snapshot terakhir
│   ├── sessions\<id>\  claude-settings.json (settings + hooks + statusLine yang di-generate per sesi)
│   └── webview\        data WebView2
└── dev\            config\, device.json, state\   (MOA_HOME saat `task dev`)
```

`config.json` (dibuat otomatis saat pertama jalan):
```json
{
  "projects": [{ "id": "okanote", "name": "OkaNote", "path": "okanote" }],
  "profiles": [
    { "id": "claude",   "name": "Claude",      "provider": "claude",   "skipPermissions": true },
    { "id": "agy",      "name": "Antigravity", "provider": "agy",      "skipPermissions": true },
    { "id": "opencode", "name": "OpenCode",    "provider": "opencode", "skipPermissions": true }
  ],
  "ui": { "defaultView": "chat" },
  "terminal": { "fontFamily": "Cascadia Mono", "fontSize": 14, "scrollback": 10000 },
  "ringBufferBytes": 2097152
}
```
- `path` relatif terhadap `codeRoot`, atau absolut.
- Profil opsional berisi `args[]` dan `env{}`, dengan nilai `${env:NAME}`.
- Config dibaca ulang setiap request (tanpa watcher). Error parse ditampilkan di UI dengan nomor baris.

---

## 7. Desain per domain

### 7.1 `core/home` & `core/logging`
- `home.Root()` = `MOA_HOME` atau `%USERPROFILE%\.moa`. Ada helper `Bin()`, `Config()`, `State()`, `Device()`. Folder dibuat saat start.
- Logger `log/slog` ke `state/daemon.log`. Dipotong kalau lebih dari 5 MB saat start.

### 7.2 `core/config`
- Tipe: `Config`, `Project`, `Profile`, `Device`.
- `Load()` → validasi: id unik, provider dikenal, path proyek di-resolve (flag `missing`).
- `${env:NAME}` di-expand memakai env segar dari `launcher`.
- Handler `config.get`.

### 7.3 `core/launcher`
- `Resolve(name string, device Device) (Command, error)`:
  1. override `device.binaries[name]`;
  2. `LookPath` dengan PATH dari env segar;
  3. kalau `.cmd` adalah shim npm (regex `%dp0%\\(node_modules\\[^"]+)` / `%~dp0\…`), hasilnya `node <script>`;
  4. fallback `cmd.exe /d /c`.
- `UserEnv()` membaca `HKCU\Environment` + `HKLM\…\Session Manager\Environment`, meng-expand `%VAR%`, lalu menggabungkan PATH user + system. Dibaca ulang setiap sesi dibuat.
- Test: fixture shim npm (`claude.cmd`, `opencode.cmd`) di `testdata/`.

### 7.4 `core/providers` — interface
```go
type Mode int // New, Continue, Resume

type LaunchRequest struct {
    Project config.Project; Profile config.Profile; Mode Mode; ResumeID string
    MoaSessionID string; CfgDir, StateDir string; Env []string
}
type LaunchSpec struct { Command string; Args []string; Env []string; Dir string; Sidecar *SidecarSpec }

type Provider interface {
    ID() string
    Launch(LaunchRequest) (LaunchSpec, error)
    EncodeText(text string) []byte   // chat bar → PTY (default: bracketed paste + "\r")
    InterruptKeys() []byte           // tombol Stop (default: ESC)
}
// Capability opsional, dicek dengan type assertion:
type HistoryProvider    interface { ListHistory(ctx, project) ([]HistoryEntry, error) }
type UsageProvider      interface { PollUsage(ctx) ([]UsageWindow, error); PollInterval() time.Duration }
type TranscriptProvider interface { Watch(ctx, s SessionRef, out chan<- transcript.Event) error }
type PromptProvider     interface { WatchPrompts(ctx, s SessionRef, out chan<- prompts.Event) error
                                    Answer(s SessionRef, promptID string, choice prompts.Answer) ([]byte, error) }
type SessionIDResolver  interface { ResolveAgentSessionID(ctx, s SessionRef) (string, error) }
```

### 7.5 Detail per provider

| | **claude** | **agy** | **opencode** |
|---|---|---|---|
| Baru | `claude --session-id <uuid>` (uuid dibuat moa) | `agy` | `opencode --port <acak>` |
| Lanjutkan | `--continue` | `--continue` | `--continue --port <acak>` |
| Resume | `--resume <id>` | `--resume <id>` ✓ | `-s <id> --port <acak>` |
| Skip izin | `--dangerously-skip-permissions` | `--dangerously-skip-permissions` | config `permission` lewat env/config (**spike S5**) |
| Settings | `--settings state/sessions/<id>/claude-settings.json` = merge `config/claude/settings.json` + hooks moa + statusLine moa; `--mcp-config`, `--append-system-prompt-file` kalau file-nya ada | `--settings config/agy/settings.json` kalau ada | env `OPENCODE_CONFIG` hanya kalau `config/opencode/opencode.json` ada |
| Id sesi agent | dari hook `SessionStart` (`session_id`, `transcript_path`) | ACP `session/list` → entri terbaru dengan `cwd` = proyek, `updatedAt` ≥ waktu start | API TUI `/session/status` atau `/api/session/active` |
| Riwayat | scan `~/.claude/projects/<encode(path)>/*.jsonl` (encode: non-alfanumerik → `-`); judul = `custom-title` terakhir → summary → pesan user pertama; baca ≤ 64 KB pertama + mtime; cache per file (mtime) | ACP `session/list` (filter `cwd` sendiri, case-insensitive, normalisasi `/C:/…`) ✓ | `opencode session list --format json` dengan `cwd` = proyek |
| Transcript | tail `transcript_path` (polling 300 ms, baca hanya byte baru). Map `user`/`assistant` → blok `text`, `thinking`, `tool_use`, `tool_result`; tipe lain diabaikan | ACP `session/load` memutar ulang riwayat sebagai `session/update` (`user_message_chunk`, `agent_message_chunk`, `tool_call`, `tool_call_update`, `plan`) ✓; di-load ulang setelah output PTY diam 1 detik (**spike S3**) | API TUI: `GET /session/{id}/message` (snapshot) + SSE `GET /event` (live) |
| Usage | stdin statusLine `rate_limits.five_hour/seven_day.{used_percentage,resets_at}` → `POST /statusline` | `agy -p /usage` setiap 5 menit → TSV `grup\tlimit\tsisa%\|disabled\treset` ✓ | — |
| Prompt terstruktur | hook `Notification` (izin / menunggu input) + `tool_use` `AskUserQuestion` / `ExitPlanMode` yang belum punya `tool_result`. Jawaban = keystroke (**spike S6**) | — (generik) | `/api/session/{id}/permission` & `/question` + `…/reply` lewat API |
| Input teks | bracketed paste + `\r` | bracketed paste + `\r` (**dicek di S1**) | bracketed paste + `\r` |
| Stop | `ESC` | `ESC` | `ESC` |

**Sidecar agy:** satu proses `agy acp` per daemon (lazy, di-restart kalau mati) dipakai bersama oleh history, transcript, dan id sesi lewat `core/acp`.

### 7.6 `core/sessions` (+ `pty`)
- `Session { ID, ProjectID, ProfileID, AgentSessionID, Mode, State(running|exited), ExitCode, CreatedAt }`.
- **Start:** `launcher` → `provider.Launch` → `pty.Start` (ConPTY, ukuran awal 120×32) → masuk Job Object → goroutine baca output (selalu jalan) → ring buffer + fan-out ke subscriber (channel ber-buffer; subscriber lambat diputus).
- Env tambahan: `MOA_SESSION_ID`, `MOA_HOME`, `TERM=xterm-256color`, `COLORTERM=truecolor`.
- **Attach:** replay buffer → stream live. Resize pertama setelah attach → `rows-1` lalu `rows` supaya TUI menggambar ulang.
- **Input:** semua byte ke PTY lewat `session.WriteInput` (mutex). `input.*` di daemon memanggil provider untuk encoding.
- **Kill:** tutup PTY → tunggu 3 detik → terminate. Event `session.exited`.
- Mencegah duplikat resume: `create{mode:resume}` dengan `AgentSessionID` yang sudah aktif → kembalikan sesi yang ada (`alreadyOpen: true`).

### 7.7 `core/history`, `core/usage`
- **history:** `history.list{projectId, profileId, limit?, query?}` → `[{id, title, updatedAt}]`. Diurutkan terbaru dulu. Cache 10 detik.
- **usage:** poller per profil yang punya `UsageProvider` (agy: 5 menit + `usage.refresh`); data push dari statusline (claude). Disimpan di `state/usage.json`. Event `usage.updated`.

### 7.8 `core/transcript`
- Model netral: `Message{ID, Role(user|assistant|system), Time, Blocks[]}`, `Block{Kind(text|thinking|tool), Text, Tool{Name, Title, Input, Output, Status, Diff?}}`.
- `transcript.subscribe{sessionId}` → snapshot, lalu event `transcript.appended` / `transcript.updated` (berdasarkan `Message.ID`).
- Judul tool dibuat ramah: `Read` → "Membaca <file>", `Edit`/`Write` → "Mengedit <file>", `Bash` → "Menjalankan <cmd>". Diff ditampilkan untuk Edit (old/new string).

### 7.9 `core/prompts`
- Model: `Prompt{ID, SessionID, Kind(question|permission|plan|generic), Title, Body, Options[{id, label, hint}], AllowText}`.
- Sumber: `PromptProvider` (claude, opencode). Event `prompts.opened` / `prompts.closed`. `prompts.answer{promptId, optionId|text}` → provider menghasilkan keystroke atau memanggil API.
- **Generik** dideteksi di **frontend** (`ui/modules/prompts/detect.ts`): output PTY diam > 1,5 detik **dan** baris layar terakhir cocok pola menu/pilihan (`❯`, `>` di awal baris pilihan, `(y/n)`, `[1-9]\.`) → popup dengan potongan layar dari buffer xterm. Tombol keyboard di chat bar selalu bisa membukanya manual.

### 7.10 `daemon/` & `client/` & `app/`
- **daemon:** `127.0.0.1:0`, token 32 byte (hex), `daemon.json` ditulis atomik (tmp + rename). Single instance: kalau `daemon.json` ada dan `GET /health` dengan token berhasil, daemon baru langsung keluar.
- **Idle shutdown:** 0 sesi + 0 koneksi kontrol selama 60 detik → keluar dan hapus `daemon.json`.
- **Auth:** token di query (`?token=`) untuk WS, header `X-Moa-Token` untuk POST. Origin harus ada di allow list. Mode `--dev` juga mengizinkan `http://localhost:*`.
- **client:** `Discover()` membaca `daemon.json`. Dipakai `app/` dan subcommand `hook` / `statusline`.
- **app:** `EnsureDaemon()`:
  1. ping;
  2. kalau gagal, spawn `moa_daemon.exe` (di sebelah `moa.exe` atau `MOA_DAEMON_PATH`) dengan `DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP | CREATE_NO_WINDOW`;
  3. tunggu `daemon.json` ≤ 3 detik;
  4. kembalikan `{url, token}`.

  `OpenConfigFolder()`, `OpenURL()`. Jendela: 1280×800, min 900×560, path data WebView2 = `state/webview`.

---

## 8. Protokol v1 (hanya boleh bertambah)

**Kontrol:** `GET /ws/control?token=` — JSON `{id?, type, data}`. Request punya `id`, response membawa `id` yang sama, dan event tanpa `id`.

| Pesan | Request | Response / Event |
|---|---|---|
| `hello` | `{protocolVersion, client}` | `{protocolVersion, daemonVersion}` |
| `config.get` | – | `{projects[], profiles[], ui, terminal, errors[]}` |
| `config.openFolder` | – | – |
| `session.list` | – | `[Session]` |
| `session.create` | `{projectId, profileId, mode, resumeId?}` | `Session` (+`alreadyOpen`) |
| `session.kill` / `session.remove` | `{id}` | – |
| `input.text` | `{sessionId, text}` | – |
| `input.keys` | `{sessionId, keys:"up"\|"down"\|"enter"\|"esc"\|"1".."9"\|"ctrl+c"}` | – |
| `input.stop` | `{sessionId}` | – |
| `history.list` | `{projectId, profileId, limit?, query?}` | `[{id, title, updatedAt}]` |
| `usage.get` / `usage.refresh` | – / `{profileId}` | `[{profileId, windows[{group, name, pct, kind:used\|remaining, resetsAt, disabled}]}]` |
| `transcript.subscribe` / `.unsubscribe` | `{sessionId}` | snapshot `[Message]` |
| `prompts.answer` | `{promptId, optionId?, text?}` | – |
| **Event** | | `session.created\|exited\|removed\|updated`, `usage.updated`, `transcript.appended\|updated`, `prompts.opened\|closed` |

**Stream PTY:** `GET /ws/session/{id}?token=`. Server mengirim byte mentah (diawali replay). Klien mengirim biner untuk keystroke terminal langsung, dan teks JSON `{"type":"resize","cols","rows"}`.

**Ingest (dari CLI agent):** `POST /hook` dan `POST /statusline` dengan header token. Body = JSON stdin asli + `moaSessionId`.

---

## 9. UI

- **Layout:** `[sidebar | rail]` + `[tab bar + ViewToggle]` + `[ChatView | TerminalView]` + `[prompt popup + ChatBar]`.
- **xterm tetap hidup per tab di kedua mode** (disembunyikan di mode Chat). Ia jadi sumber potongan layar untuk popup generik. WebGL hanya dipasang di tab yang sedang tampil dalam mode Terminal.
- **Shortcut:**
  | Shortcut | Fungsi |
  |---|---|
  | `Ctrl+Tab` / `Ctrl+Shift+Tab` | Pindah tab |
  | `Ctrl+Shift+B` | Sembunyikan/tampilkan sidebar |
  | `Ctrl+Shift+M` | Toggle Chat/Terminal |
  | `Enter` / `Shift+Enter` | Kirim / baris baru di chat bar |
  | `Esc` | Stop, saat chat bar fokus dan input kosong |
  | `Ctrl+C` | Di terminal: menyalin kalau ada teks terpilih, selain itu diteruskan |
  | `Ctrl+V`, `Ctrl+Shift+C/V` | Paste / copy-paste |

  Tidak ada `Ctrl+W` / `Ctrl+F` / `Ctrl+B` (dipakai TUI).
- **Chat:** auto-scroll kecuali kalau user sedang scroll ke atas (tombol "↓ terbaru"). Markdown di-sanitize. Blok kode punya tombol salin. Thinking dan tool tertutup secara default, kecuali diff Edit terbaru.
- **Tab baru** membuka mode Chat (`ui.defaultView`). Sesi yang transcript-nya belum siap menampilkan "Menyiapkan percakapan…".
- **Status UI** (`sidebarCollapsed`, profil terakhir) disimpan lewat daemon ke `state/ui.json`.

---

## 10. Build, dev, install (`Taskfile.yml`)

| Task | Isi |
|---|---|
| `task dev` | build `moa_daemon` dev → `wails3 dev` (`MOA_HOME=~/.moa/dev`, `MOA_DAEMON_PATH=build/bin/moa_daemon.exe`, daemon `--dev`) |
| `task build` | `build/bin/moa.exe` + `build/bin/moa_daemon.exe`; versi lewat `-ldflags -X moa/version.Version=` |
| `task test` | `go test ./...` + `cd ui && npm run check` |
| `task install` | `scripts/install.ps1`: salin ke `~/.moa/bin`, lewati `moa_daemon.exe` kalau terkunci (dengan peringatan), buat shortcut Start Menu |
| `task clean` | hapus `build/` |

---

## 11. Urutan pengerjaan

Satu alur berkelanjutan dengan titik cek. Kolom **Effort** = rekomendasi level effort Claude.

| # | Milestone | Isi | Selesai kalau | Effort |
|---|---|---|---|---|
| M0 | Prasyarat & repo | `winget install GoLang.Go`, `go install …/wails3@v3.1.0`, `wails3 doctor`; `git init`; `AGENTS.md`, `CLAUDE.md`, `docs/PLAN.md`, `IDEAS.md`, `.gitignore` | doctor bersih, commit pertama | medium |
| M1 | Scaffold + **spike PTY** | `wails3 init -n moa -t svelte-ts` → `cmd/moa` + `ui/` (Svelte ^5); test go-pty: `cmd /c echo`, `claude --version`, `agy --help`; satu xterm di jendela menjalankan `claude` (masih in-process); catat origin Wails asli dan opsi path WebView2 | claude bisa dipakai normal di jendela moa | xhigh |
| M2 | **Spike provider** (S2–S6, lihat §12) | skrip uji kecil di `scratch/` (tidak di-commit) | setiap spike punya hasil + keputusan fallback tertulis di `docs/PLAN.md` | high |
| M3 | Fondasi core | `home`, `logging`, `config`, `launcher`, `providers` (Launch + Encode + Interrupt untuk 3 provider) + unit test | `task test` lulus | high |
| M4 | Sesi + daemon | `sessions` + `pty` + Job Object, `daemon` + `rpc`, `proto` (session, input, config), `client`, `app` (EnsureDaemon), `cmd/*` | create → attach → replay → kill lewat test `httptest`; tutup lalu buka app, sesi masih hidup | xhigh |
| M5 | UI dasar (terminal) | `core/` UI, `connection`, `layout` (sidebar + rail + toggle), `profiles`, `projects`, `tabs`, `terminal`, `chatbar` (input → `input.text`) | **mulai bisa dogfooding** dalam mode Terminal | medium |
| M6 | Riwayat | `core/acp`, `history` + 3 provider, UI `history` | resume dari riwayat untuk 3 provider; tidak ada duplikat tab | high |
| M7 | Usage | `usage`, claude `settings.go` (merge settings + statusLine + hooks), subcommand `statusline` / `hook`, agy `/usage` | badge claude + agy tampil | high |
| M8 | Chat view | `transcript` + 3 provider, UI `chat` (markdown, tool, thinking, diff) | percakapan nyata 3 provider tampil benar di Chat; toggle tanpa restart | high |
| M9 | Popup input | `prompts` (claude, opencode) + UI `prompts` (terstruktur + generik + `detect.ts`) | AskUserQuestion claude dan izin opencode bisa dijawab dari popup; menu `/model` lewat popup generik | high |
| M10 | Rilis & polish | `task install`, ikon, pesan error, banner, checklist §13, `IDEAS.md` | semua checklist §13 lulus; dipakai seharian | medium |

Commit lokal di setiap milestone. Repo GitHub private (`gh repo create moa --private`) dibuat setelah user memasang `gh`, login sendiri, dan menyetujui.

---

## 12. Risiko & spike (dikerjakan di M1–M2)

| # | Yang diuji | Kalau gagal |
|---|---|---|
| S1 | go-pty + ConPTY menjalankan claude/agy/opencode dengan benar (warna, resize, Ctrl+C, bracketed paste) | ganti ke `charmbracelet/x/conpty` |
| S2 | `opencode --port` di TUI membuka API yang sama dengan `opencode serve` | jalankan `opencode serve` sidecar per proyek dan TUI `opencode attach <url>`; atau chat view opencode dari polling `opencode export` |
| S3 | ACP `session/load` agy saat TUI agy aktif di sesi yang sama (tidak bentrok, tidak "mengambil alih") | chat view agy hanya di-refresh saat tab masuk mode Chat / tombol refresh |
| S4 | `--settings` claude: statusLine + hooks (`SessionStart`, `Notification`) aktif, juga dengan dialog workspace trust | usage claude dari hook saja / ditunda; id sesi dari `--session-id` + jsonl terbaru |
| S5 | skip izin opencode tanpa menulis ke folder proyek (env/config) | profil opencode tanpa skip, dan izin ditangani popup lewat API |
| S6 | pemetaan keystroke untuk menjawab AskUserQuestion / izin / plan di TUI claude | pakai popup generik untuk claude juga |
| R1 | format internal (jsonl claude, output `/usage` agy) berubah saat update | parser toleran + test fixture; tampilkan "format tidak dikenal" tanpa crash |
| R2 | konteks WebGL habis | WebGL hanya di 1 tab aktif |

---

### Hasil spike (2026-11-28)
| # | Hasil |
|---|---|
| S1 | ✓ go-pty/ConPTY menjalankan `cmd`, `claude.exe`, `agy.exe`, `opencode.exe`. Shim npm claude/opencode menunjuk ke **`.exe` native** (`%dp0%\node_modules\…\bin\*.exe`), jadi launcher menjalankan exe-nya langsung. Bracketed paste + `\r` mengirim prompt claude dengan benar. |
| S2 | ✓ TUI `opencode --port N` membuka API yang sama dengan `opencode serve` (`/session`, `/session/status`, `/api/session/active`). |
| S3 | ✓ ACP `session/load` agy berjalan selagi TUI agy membuka sesi yang sama; TUI tetap hidup. **Catatan implementasi:** (1) proses `agy acp` yang hidup lama menyimpan sesi yang sudah di-load dan tidak menerima giliran baru dari TUI, jadi transcript memakai **proses ACP sekali-pakai per load** (`acp.OneShotLoad`), dengan jeda min 3 detik dan menunggu output diam; (2) **jangan pernah** memanggil `session/close`, karena agy membatalkan giliran yang sedang jalan (`ForceStopCascadeTree`); mematikan proses ACP aman. `session/list` tetap memakai proses yang hidup lama. |
| S4 | ✓ `--settings <file>` mengaktifkan statusLine + hooks. `SessionStart` memberi `session_id` (= `--session-id`) dan `transcript_path`; `Stop` memberi `last_assistant_message`; statusLine memberi `rate_limits.five_hour/seven_day.{used_percentage,resets_at}`. **Penting:** env `CLAUDE_*`/`ANTHROPIC_*` yang diwarisi dari proses induk membuat transcript tidak tertulis, jadi launcher **wajib** membangun env bersih dari registry. Transcript juga punya entri `ai-title` (judul otomatis). |
| S5 | ✓ `OPENCODE_CONFIG_CONTENT='{"permission":"allow"}'` digabung dengan config user (model/provider 9router tetap). |
| S6 | ✓ AskUserQuestion: menekan angka `N` langsung memilih opsi ke-N (tanpa Enter). `tool_result` berisi jawaban. |

## 13. Verifikasi

**Otomatis (`task test`):**
- `config`: parse, default, `${env:}`, path relatif/absolut/hilang.
- `launcher`: shim npm (fixture), override binaries.
- `providers`: argumen per Mode × skipPermissions × file config ada/tidak; merge settings claude.
- **Parser dengan fixture:** jsonl claude (termasuk tipe tak dikenal), event ACP agy, JSON opencode (session list, message, event), TSV `/usage`, JSON statusline/hook.
- `sessions`: echo lewat PTY, ring buffer melingkar, fan-out, kill → exited, dedup resume.
- `daemon`: token/Origin salah ditolak; create → attach → replay; idle shutdown (dengan timer dipersingkat).
- UI: `svelte-check` bersih.

**Uji modularitas:** comment baris `history` dan `usage` di `modules.go` + `modules.ts`, lalu build. App tetap jalan tanpa kedua fitur itu. Setelah itu kembalikan.

**Checklist manual (build stable terpasang):**
1. 3 provider × 2 proyek: Baru, Lanjutkan, resume dari riwayat, dan tab tidak dobel.
2. Mode Chat: pesan, thinking, tool, diff, dan markdown tampil benar. Toggle bolak-balik tanpa kehilangan apa pun.
3. Chat bar: teks multi-baris terkirim utuh, dan **Stop** menghentikan agent di ketiga provider.
4. Popup: AskUserQuestion claude, izin opencode (profil tanpa skip), dan menu `/model` lewat generik.
5. Usage claude muncul setelah respons pertama; agy muncul dalam 5 menit atau saat refresh.
6. Tutup lalu buka jendela: tab, mode, dan output kembali; sesi tetap jalan.
7. `task dev` bersamaan dengan stable: terpisah total.
8. `task install` saat daemon hidup: sesi tetap hidup.
9. Tutup semua: daemon keluar ≤ 60 detik, dan tidak ada proses agent tersisa (cek Task Manager).
10. Sidebar collapse dan shortcut bekerja; `Ctrl+C` / `Ctrl+V` sesuai aturan.
11. **Anggaran performa:** buka app < 2 detik; RAM `moa.exe` + WebView2 + `moa_daemon.exe` < ~200 MB dengan 3 sesi (di luar proses agent); CPU idle ≈ 0%.
12. Tidak ada file moa di luar `~/.moa\` (cek `%APPDATA%`, `%LOCALAPPDATA%`, dan folder proyek: `git status` bersih).

**Kriteria selesai Versi 0:** user bisa kerja seharian penuh hanya pakai moa.
