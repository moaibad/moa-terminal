# Providers

How moa runs each agent: claude, agy and opencode.

| | **claude** | **agy** | **opencode** |
|---|---|---|---|
| New / Continue / Resume | `--session-id <uuid>` / `--continue` / `--resume <id>` | — / `--continue` / `--resume <id>` | `--port N` / `--continue` / `--session <id>` |
| Skip permissions | `--dangerously-skip-permissions` | `--dangerously-skip-permissions` | `OPENCODE_CONFIG_CONTENT={"permission":"allow"}` (merged with the user's config) |
| Central settings | `--settings state/sessions/<id>/claude-settings.json` = user's `config/claude/settings.json` + moa hooks + statusLine; `--mcp-config`, `--append-system-prompt-file` when present | `--settings config/agy/settings.json` when present | `OPENCODE_CONFIG` when `config/opencode/opencode.json` exists |
| Agent session id | known up front; `SessionStart` hook gives `transcript_path` | one-shot ACP `session/list`, newest in the folder not bound to another tab and not existing at launch | TUI API `GET /session`, newest created in the folder, not bound elsewhere, no child sessions |
| History | `~/.claude/projects/<encoded path>/*.jsonl`; title = custom title → AI title → first user message | ACP `session/list` (filtered by `cwd` in moa) | `opencode session list --format json` (filtered by folder) |
| Chat transcript | incremental tail of the jsonl | **one-shot `agy acp` process per load** (`session/load`), at most every 3 s, after output settles | TUI API `GET /session/{id}/message` |
| Usage | statusLine `rate_limits.five_hour/seven_day` | `agy -p /usage` every 5 min while a window is open | — |
| Structured prompts | `PreToolUse`/`PostToolUse`/`PostToolUseFailure` hooks on `AskUserQuestion` (single question); answer = digit, custom text = "Type something" digit, pause, text (control characters removed), pause, Enter | — (menu card read from the screen) | `GET /question` and `GET /permission` (the TUI's own asks, filtered to the tab's session) answered at `/question/{id}/reply` and `/permission/{id}/reply`; the session-scoped `/api/session/{id}/question` and `/permission` are read too, each request once. A question's missing `custom` means a typed answer is allowed. Several questions, or one with `multiple`, become a form (`Prompt.questions`), replied with every answer at once |

Launcher: `device.json` override → `LookPath` with the user's fresh environment (`Token.Environ(false)`, so nothing leaks from the daemon's parent) → npm `.cmd` shims are followed to their real `.exe` (or `node <script>`).
