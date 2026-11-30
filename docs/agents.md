# Agents in moa

What moa tells the agents it runs, how each one hears it, and everything moa places outside its own folder, with how it is removed. Agents reading this: the part written for you is what `moa_daemon guide` prints (below); this file is for whoever works on moa.

## What agents are told

An agent only uses what it was told about. `core/agentkit` is the one catalogue of what moa lets a session's agent do (PLAN 6c), and `moa_daemon guide` prints it exactly as the agents read it:

```
moa_daemon guide
```

It holds:

- **What moa is**, that `$MOA_SESSION_ID` is set in the tab, and the full path of `moa_daemon`.
- **Notes** (`agentkit.Note`), things that are not commands. Today: *What the user attaches*, written by `core/attachments` (`attachments.Note()`): files come as paths after the message, a Browser screenshot is `browser-<time>.png`, and a picked element is two files, `element-<id>.md` (page, selector, text, attributes, HTML, siblings with `<!-- SELECTED -->`, computed styles) and `element-<id>.png`.
- **Tools** (`agentkit.Tool`), the `moa_daemon` commands. Today: `browser` (`core/browser/tool.go`), whose usage is also its `--help`.

To add a tool or a note: the domain describes it once, and `agentKit()` in `cmd/moa_daemon/modules.go` gets one more entry. Every agent below then hears of it, through the same text.

## How each agent hears it

| Agent | Channel | Written where | Checked |
|---|---|---|---|
| claude | `--append-system-prompt-file`, the kit merged with the user's `~/.moa/config/claude/append-prompt.md` (moa's first) | `~/.moa/state/sessions/<id>/moa-instructions.md` | claude 2.1.3xx |
| opencode | the file's path appended to `instructions` in `OPENCODE_CONFIG_CONTENT`, the user's entries kept | the same file | opencode 1.19.6 |
| agy | moa's **agy plugin**: one rule telling agy to run `moa_daemon guide` (see below) | `~/.gemini/config/plugins/moa` (agy's own copy) | agy, 2026-11-30 |
| shell | nothing: no agent | — | — |

### agy's plugin

agy has no flag, setting or env var for an extra system prompt (google-antigravity/antigravity-cli#892 asks for one; IDEAS.md has the research). It does have plugins, installed and removed with its own commands, and a plugin's `rules/AGENTS.md` is read in every session. moa's plugin (`core/providers/agy/plugin.go`) is:

- **A pointer, not a copy.** Its rule says to run `moa_daemon guide`, so it never goes stale and holds no path: a dev and a stable moa share it. `MOA_DAEMON` in an agy tab is the full path, for a PATH without `~/.moa/bin`.
- **Only active in moa.** The rule applies only when `MOA_SESSION_ID` is set. Checked 2026-11-30 with a test word in the rule: an agy run with the variable answered with it, one without answered that it had none.
- **Installed by moa when an agy tab starts**, from `~/.moa/state/agy-plugin/moa` with `agy plugin install`, which copies it to `~/.gemini/config/plugins/moa` and replaces an older copy. It is only reinstalled when its text changed: otherwise starting a tab costs two small reads.
- **The user's choice holds.** `agy plugin disable moa` turns it off, and agy keeps it off across moa's reinstalls. `agy plugin uninstall moa` removes it, and moa doesn't put it back (the footprint manifest remembers it was moa's).
- **Never touched by tests**: only a provider that knows `moa_daemon`'s path (the real daemon) installs it.

## What moa places outside `~/.moa`

All of moa's data lives in `~/.moa` (or `MOA_HOME`). What must live elsewhere is listed here, and each is taken away by `moa_daemon uninstall`:

| What | Where | Placed by | Removed by uninstall |
|---|---|---|---|
| agy plugin `moa` | `~/.gemini/config/plugins/moa`, and its key in `~/.gemini/config/config.json` | the daemon, when an agy tab starts; **recorded in the footprint manifest** | `agy plugin uninstall moa` (removes both); without agy, the folder alone |
| Start Menu shortcut (Windows) | `%APPDATA%\Microsoft\Windows\Start Menu\Programs\moa.lnk` | `scripts/install.ps1` | deleted |
| moa.app (macOS) | `~/Applications/moa.app` | `wails task install` | deleted |
| Browser pane data (macOS 14+) | under `~/Library/WebKit` (WebKit picks the place; PLAN 6b) | WebKit | **not yet**: no public API names its folder |

Not moa's, and never removed: the agents' own conversations, history and settings (`~/.claude`, `~/.gemini`, opencode's data). They belong to the user, whether moa started them or not.

**The footprint manifest** (`core/footprint`, `~/.moa/state/footprint.json`) records each thing the daemon places outside `~/.moa` the moment it does: kind, name, path, when. A new kind of footprint needs three things: its `footprint.Kind…` constant, a `Record` where it is placed, and its undo in `cmd/moa_daemon/uninstall.go` (an unknown kind is only removed by path, and only if that path is a moa plugin folder). What the installer places is known to `uninstall` itself (`installedItems`), since the daemon never sees it.

## Uninstalling

```
moa_daemon uninstall          # lists what it would remove, removes nothing
moa_daemon uninstall --yes    # removes
```

With `--yes`, in this order: the daemon ends its sessions and exits; moa's other programs running from `~/.moa/bin` (the window) are stopped; each footprint entry is undone its own way; the installer's shortcut or app goes; then `~/.moa`. On Windows the running `moa_daemon.exe` can't delete itself, so every other file goes at once and a hidden `cmd` removes the folder a few seconds after it exits.

A dev or test home (`MOA_HOME`) removes only its own folder and its own footprint, and leaves the agy plugin while the main moa still lists it, and the installer's shortcut or app always.

## Notes

- `agy -p /help` and `agy -p /usage`, which moa runs, leave no conversation in agy's history. Run from Git Bash they do: MSYS turns `/help` into `C:/Program Files/Git/help`, which agy takes as a prompt and saves (found 2026-11-30 while testing; the same MSYS rewrite `cygpath -u` undoes for `moa_daemon browser`, PLAN 6b).
